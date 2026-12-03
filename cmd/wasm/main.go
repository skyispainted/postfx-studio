//go:build js && wasm

// The PostFX engine for the browser.  It registers globalThis.postfx and
// blocks; the page runs one instance per Web Worker.
//
// A worker holds two sequences: orig (what was loaded: PNGs or decoded video
// frames) and cur (what effects render from: orig, or orig after background
// removal).  Matting always reads orig, so it can be redone or undone.
//
//	postfx.layerTypes()                         -> JSON [{type,label,help,params}]
//	postfx.builtins()                           -> JSON [preset]
//	postfx.load(names[], Uint8Array[])          -> JSON {w,h,n,tint,bbox} (PNG files)
//	postfx.loadRaw(names[], w, h, Uint8Array[]) -> same, from straight RGBA frames
//	postfx.setFrames(w, h, Uint8Array[])        -> replace cur (the matted frames)
//	postfx.resetFrames()                        -> cur = orig
//	postfx.setPreset(json)                      -> JSON {tint}
//	postfx.render(i, Uint8Array)                -> rendered frame, "" | error
//	postfx.source(i, Uint8Array)                -> cur frame i
//	postfx.orig(i, Uint8Array)                  -> orig frame i
//	postfx.setMatte(json)                       -> JSON MatteInfo of frame 0
//	postfx.matte(i, view, Uint8Array)           -> view 0 result, 1 mask; JSON MatteInfo
//	postfx.png(i) / postfx.curPng(i)            -> Uint8Array PNG (rendered / cur frame)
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
	orig *engine.Sequence
	cur  *engine.Sequence
	ren  *engine.Renderer
	mat  *engine.Matter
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
		v[i] = max(0, min(255, int(c[i]*255+0.5)))
	}
	return fmt.Sprintf("#%02x%02x%02x", v[0], v[1], v[2])
}

func bytesOf(v js.Value) []byte {
	b := make([]byte, v.Length())
	js.CopyBytesToGo(b, v)
	return b
}

func info(s *engine.Sequence) string {
	an := s.Analysis()
	return jsonStr(map[string]any{"w": s.W, "h": s.H, "n": s.N, "tint": hex(an.Tint),
		"bbox": []int{an.BX0, an.BY0, an.BX1, an.BY1}})
}

func adopt(s *engine.Sequence) any {
	orig, cur, ren, mat = s, s, nil, nil
	return info(s)
}

func load(_ js.Value, args []js.Value) any {
	names, files := args[0], args[1]
	n := files.Length()
	ns := make([]string, n)
	data := make([][]byte, n)
	for i := 0; i < n; i++ {
		ns[i] = names.Index(i).String()
		data[i] = bytesOf(files.Index(i))
	}
	s, err := engine.DecodePNGs(ns, data)
	if err != nil {
		return errJSON(err)
	}
	return adopt(s)
}

func rawFrames(arr js.Value) [][]uint8 {
	out := make([][]uint8, arr.Length())
	for i := range out {
		out[i] = bytesOf(arr.Index(i))
	}
	return out
}

func loadRaw(_ js.Value, args []js.Value) any {
	names := args[0]
	w, h := args[1].Int(), args[2].Int()
	frames := rawFrames(args[3])
	ns := make([]string, len(frames))
	for i := range ns {
		ns[i] = names.Index(i).String()
	}
	s, err := engine.FromRGBA(ns, w, h, frames)
	if err != nil {
		return errJSON(err)
	}
	return adopt(s)
}

func setFrames(_ js.Value, args []js.Value) any {
	if orig == nil {
		return errJSON(fmt.Errorf("还没有载入序列"))
	}
	w, h := args[0].Int(), args[1].Int()
	s, err := engine.FromRGBA(orig.Names, w, h, rawFrames(args[2]))
	if err != nil {
		return errJSON(err)
	}
	cur, ren = s, nil
	return info(s)
}

func resetFrames(js.Value, []js.Value) any {
	if orig == nil {
		return errJSON(fmt.Errorf("还没有载入序列"))
	}
	cur, ren = orig, nil
	return info(cur)
}

func setPreset(_ js.Value, args []js.Value) any {
	if cur == nil {
		return errJSON(fmt.Errorf("还没有载入序列"))
	}
	p, err := engine.ParsePreset([]byte(args[0].String()))
	if err != nil {
		return errJSON(err)
	}
	r, err := engine.NewRenderer(cur, p)
	if err != nil {
		return errJSON(err)
	}
	ren = r
	return jsonStr(map[string]any{"tint": hex(r.Tint())})
}

func frameIndex(v js.Value) (int, error) {
	i := v.Int()
	if cur == nil || i < 0 || i >= cur.N {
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
	js.CopyBytesToJS(args[1], cur.Pix[i])
	return ""
}

func origFrame(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil {
		return err.Error()
	}
	js.CopyBytesToJS(args[1], orig.Pix[i])
	return ""
}

func setMatte(_ js.Value, args []js.Value) any {
	if orig == nil {
		return errJSON(fmt.Errorf("还没有载入序列"))
	}
	p, err := engine.ParseMatte([]byte(args[0].String()))
	if err != nil {
		return errJSON(err)
	}
	mat = engine.NewMatter(orig, p)
	_, inf := mat.Frame(0)
	return jsonStr(inf)
}

func matte(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil {
		return errJSON(err)
	}
	if mat == nil {
		return errJSON(fmt.Errorf("还没有设置抠图参数"))
	}
	px, inf := mat.Frame(i)
	if args[1].Int() == 1 {
		for k := 0; k < len(px)/4; k++ {
			v := px[4*k+3]
			px[4*k], px[4*k+1], px[4*k+2], px[4*k+3] = v, v, v, 255
		}
	}
	js.CopyBytesToJS(args[2], px)
	return jsonStr(inf)
}

func encodePNG(s *engine.Sequence, pix []uint8) any {
	img := &image.NRGBA{Pix: pix, Stride: 4 * s.W, Rect: image.Rect(0, 0, s.W, s.H)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return js.Null()
	}
	out := js.Global().Get("Uint8Array").New(buf.Len())
	js.CopyBytesToJS(out, buf.Bytes())
	return out
}

func pngFrame(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil || ren == nil {
		return js.Null()
	}
	return encodePNG(cur, ren.Frame(i))
}

func curPng(_ js.Value, args []js.Value) any {
	i, err := frameIndex(args[0])
	if err != nil {
		return js.Null()
	}
	return encodePNG(cur, cur.Pix[i])
}

func main() {
	api := map[string]any{
		"layerTypes":  js.FuncOf(func(js.Value, []js.Value) any { return jsonStr(engine.LayerTypes()) }),
		"builtins":    js.FuncOf(func(js.Value, []js.Value) any { return jsonStr(engine.Builtins()) }),
		"load":        js.FuncOf(load),
		"loadRaw":     js.FuncOf(loadRaw),
		"setFrames":   js.FuncOf(setFrames),
		"resetFrames": js.FuncOf(resetFrames),
		"setPreset":   js.FuncOf(setPreset),
		"render":      js.FuncOf(render),
		"source":      js.FuncOf(source),
		"orig":        js.FuncOf(origFrame),
		"setMatte":    js.FuncOf(setMatte),
		"matte":       js.FuncOf(matte),
		"png":         js.FuncOf(pngFrame),
		"curPng":      js.FuncOf(curPng),
	}
	js.Global().Set("postfx", js.ValueOf(api))
	select {}
}
