//go:build js && wasm

// The PostFX engine for the browser.  It registers globalThis.postfx and
// blocks; the page runs one instance per Web Worker.
//
//	postfx.layerTypes()                -> JSON [{type,label,help,params}]
//	postfx.builtins()                  -> JSON [preset]
//	postfx.load(names[], Uint8Array[]) -> JSON {w,h,n,tint} | {error}
//	postfx.setPreset(json)             -> JSON {tint} | {error}
//	postfx.render(i, Uint8Array)       -> fills W*H*4 straight RGBA, "" | error
//	postfx.source(i, Uint8Array)       -> the unprocessed frame
//	postfx.png(i)                      -> Uint8Array PNG of the rendered frame
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"syscall/js"

	"postfx/engine"
)

var (
	seq *engine.Sequence
	ren *engine.Renderer
)

func jsonStr(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return b.String()
}

func errJSON(err error) string { return jsonStr(map[string]string{"error": err.Error()}) }

func hex(c [3]float64) string {
	v := [3]int{}
	for i := range c {
		v[i] = int(c[i]*255 + 0.5)
		v[i] = max(0, min(255, v[i]))
	}
	return fmt.Sprintf("#%02x%02x%02x", v[0], v[1], v[2])
}

func load(_ js.Value, args []js.Value) any {
	names, files := args[0], args[1]
	n := files.Length()
	ns := make([]string, n)
	data := make([][]byte, n)
	for i := 0; i < n; i++ {
		ns[i] = names.Index(i).String()
		f := files.Index(i)
		b := make([]byte, f.Length())
		js.CopyBytesToGo(b, f)
		data[i] = b
	}
	s, err := engine.DecodePNGs(ns, data)
	if err != nil {
		return errJSON(err)
	}
	seq, ren = s, nil
	an := s.Analysis()
	return jsonStr(map[string]any{"w": s.W, "h": s.H, "n": s.N, "tint": hex(an.Tint),
		"bbox": []int{an.BX0, an.BY0, an.BX1, an.BY1}})
}

func setPreset(_ js.Value, args []js.Value) any {
	if seq == nil {
		return errJSON(fmt.Errorf("还没有载入序列"))
	}
	p, err := engine.ParsePreset([]byte(args[0].String()))
	if err != nil {
		return errJSON(err)
	}
	r, err := engine.NewRenderer(seq, p)
	if err != nil {
		return errJSON(err)
	}
	ren = r
	return jsonStr(map[string]any{"tint": hex(r.Tint())})
}

func frameIndex(v js.Value) (int, error) {
	i := v.Int()
	if seq == nil || i < 0 || i >= seq.N {
		return 0, fmt.Errorf("帧号 %d 越界", i)
	}
	return i, nil
}

func render(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil {
		return err.Error()
	}
	if ren == nil {
		return "还没有设置预设"
	}
	js.CopyBytesToJS(args[1], ren.Frame(i))
	return ""
}

func source(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil {
		return err.Error()
	}
	js.CopyBytesToJS(args[1], seq.Pix[i])
	return ""
}

func pngFrame(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil || ren == nil {
		return js.Null()
	}
	img := &image.NRGBA{Pix: ren.Frame(i), Stride: 4 * seq.W, Rect: image.Rect(0, 0, seq.W, seq.H)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return js.Null()
	}
	out := js.Global().Get("Uint8Array").New(buf.Len())
	js.CopyBytesToJS(out, buf.Bytes())
	return out
}

func main() {
	api := map[string]any{
		"layerTypes": js.FuncOf(func(js.Value, []js.Value) any { return jsonStr(engine.LayerTypes()) }),
		"builtins":   js.FuncOf(func(js.Value, []js.Value) any { return jsonStr(engine.Builtins()) }),
		"load":       js.FuncOf(load),
		"setPreset":  js.FuncOf(setPreset),
		"render":     js.FuncOf(render),
		"source":     js.FuncOf(source),
		"png":        js.FuncOf(pngFrame),
	}
	js.Global().Set("postfx", js.ValueOf(api))
	select {}
}
