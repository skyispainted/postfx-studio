// Command postfx renders PostFX Studio presets on PNG sequences, with the
// same engine the web page runs as wasm, so batch output equals the preview.
//
//	postfx render -preset 档位4 -o out_dir src_dir
//	postfx render -preset my.json -files-from list.txt -o out_dir
//	postfx presets                 list built-in presets
//	postfx preset 档位4            print a built-in preset as JSON
//	postfx layers                  print the layer types and parameters
//	postfx compare dir_a dir_b     pixel-compare two PNG sequences
//	postfx matte -o out [-params m.json] [-scale 0.23] src_dir
//	                               resize and remove the backdrop by colour
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"postfx/engine"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "render":
		err = cmdRender(os.Args[2:])
	case "presets":
		for _, p := range engine.Builtins() {
			fmt.Printf("%s\t%s\n", p.Name, p.Note)
		}
	case "preset":
		if len(os.Args) < 3 {
			err = errors.New("用法: postfx preset <名称>")
			break
		}
		p := engine.Builtin(os.Args[2])
		if p == nil {
			err = fmt.Errorf("没有内置预设 %q", os.Args[2])
			break
		}
		err = printJSON(p)
	case "layers":
		err = printJSON(engine.LayerTypes())
	case "compare":
		err = cmdCompare(os.Args[2:])
	case "matte":
		err = cmdMatte(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		var ee exitErr
		if errors.As(err, &ee) {
			os.Exit(int(ee))
		}
		os.Exit(3)
	}
}

type exitErr int

func (e exitErr) Error() string { return fmt.Sprintf("exit %d", int(e)) }

func usage() {
	fmt.Fprint(os.Stderr, `postfx render -preset <名称|文件.json> -o <输出目录> [-seed N] [-files-from 列表.txt] [源目录或PNG...]
postfx matte -o <输出目录> [-params 抠图参数.json] [-scale 倍率] [源目录或PNG...]
postfx presets | preset <名称> | layers | compare <目录A> <目录B>
`)
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func loadPreset(s string) (*engine.Preset, error) {
	if p := engine.Builtin(s); p != nil {
		return p, nil
	}
	b, err := os.ReadFile(s)
	if err != nil {
		return nil, fmt.Errorf("预设 %q 既不是内置名称也读不到文件: %v", s, err)
	}
	return engine.ParsePreset(b)
}

// sources expands directories into their frame PNGs (postfx_title.load order).
func sources(args []string, listFile string) ([]string, error) {
	var files []string
	if listFile != "" {
		f, err := os.Open(listFile)
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if l := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff")); l != "" {
				files = append(files, l)
			}
		}
		f.Close()
	}
	for _, a := range args {
		st, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			files = append(files, a)
			continue
		}
		ents, err := os.ReadDir(a)
		if err != nil {
			return nil, err
		}
		var names []string
		for _, e := range ents {
			if !e.IsDir() {
				names = append(names, filepath.Join(a, e.Name()))
			}
		}
		files = append(files, engine.FrameFiles(names)...)
	}
	if len(files) == 0 {
		return nil, exitErr(4)
	}
	return files, nil
}

func readSeq(files []string) (*engine.Sequence, error) {
	data := make([][]byte, len(files))
	for i, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		data[i] = b
	}
	return engine.DecodePNGs(files, data)
}

func cmdRender(args []string) error {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	preset := fs.String("preset", "", "内置预设名称（档位1..6 或 1..6）或预设 JSON 文件")
	out := fs.String("o", "", "输出目录（不能是源目录）")
	seed := fs.Int64("seed", -1, "覆盖预设的 seed")
	list := fs.String("files-from", "", "按行列出源 PNG 的文本文件")
	fs.Parse(args)
	if *preset == "" || *out == "" {
		return errors.New("需要 -preset 和 -o")
	}
	p, err := loadPreset(*preset)
	if err != nil {
		return err
	}
	if *seed >= 0 {
		p.Seed = *seed
	}
	files, err := sources(fs.Args(), *list)
	if err != nil {
		if errors.Is(err, exitErr(4)) {
			return fmt.Errorf("没有源 PNG: %w", err)
		}
		return err
	}
	absOut, _ := filepath.Abs(*out)
	for _, f := range files {
		if d, _ := filepath.Abs(filepath.Dir(f)); strings.EqualFold(d, absOut) {
			return fmt.Errorf("输出目录 %s 就是源目录，不覆盖原图", *out)
		}
	}
	seq, err := readSeq(files)
	if err != nil {
		return err
	}
	r, err := engine.NewRenderer(seq, p)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	written := make([]string, seq.N)
	errs := make([]error, seq.N)
	start, end := p.FrameRange(seq.N)
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				dest := filepath.Join(*out, filepath.Base(files[i]))
				errs[i] = writePNG(dest, seq.W, seq.H, r.Frame(i))
				written[i] = dest
			}
		}()
	}
	for i := start; i <= end; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	for i := start; i <= end; i++ {
		if errs[i] != nil {
			return errs[i]
		}
	}
	for i := start; i <= end; i++ {
		fmt.Println(written[i])
	}
	return nil
}

func writePNG(path string, w, h int, pix []uint8) error {
	img := &image.NRGBA{Pix: pix, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func cmdCompare(args []string) error {
	if len(args) != 2 {
		return errors.New("用法: postfx compare <目录A> <目录B>")
	}
	fa, err := sources(args[:1], "")
	if err != nil {
		return err
	}
	fb, err := sources(args[1:], "")
	if err != nil {
		return err
	}
	if len(fa) != len(fb) {
		return fmt.Errorf("帧数不同: %d vs %d", len(fa), len(fb))
	}
	a, err := readSeq(fa)
	if err != nil {
		return err
	}
	b, err := readSeq(fb)
	if err != nil {
		return err
	}
	if a.W != b.W || a.H != b.H {
		return fmt.Errorf("尺寸不同")
	}
	diff, maxd, frames := 0, 0, 0
	for i := range a.Pix {
		fd := 0
		for k := range a.Pix[i] {
			d := int(a.Pix[i][k]) - int(b.Pix[i][k])
			if d != 0 {
				fd++
				maxd = max(maxd, d, -d)
			}
		}
		if fd > 0 {
			frames++
			diff += fd
		}
	}
	fmt.Printf("%d 帧，%d 帧有差异，%d 个通道值不同，最大差 %d\n", a.N, frames, diff, maxd)
	if diff > 0 {
		return exitErr(1)
	}
	return nil
}

func cmdMatte(args []string) error {
	fs := flag.NewFlagSet("matte", flag.ExitOnError)
	out := fs.String("o", "", "输出目录（不能是源目录）")
	params := fs.String("params", "", "抠图参数 JSON 文件（缺省 = 自动取边框底色、反混合）")
	scale := fs.Float64("scale", 1, "先缩放到这个倍率")
	list := fs.String("files-from", "", "按行列出源 PNG 的文本文件")
	fs.Parse(args)
	if *out == "" {
		return errors.New("需要 -o")
	}
	var pb []byte
	if *params != "" {
		b, err := os.ReadFile(*params)
		if err != nil {
			return err
		}
		pb = b
	}
	mp, err := engine.ParseMatte(pb)
	if err != nil {
		return err
	}
	files, err := sources(fs.Args(), *list)
	if err != nil {
		return err
	}
	absOut, _ := filepath.Abs(*out)
	frames := make([][]uint8, len(files))
	var w, h int
	for i, f := range files {
		if d, _ := filepath.Abs(filepath.Dir(f)); strings.EqualFold(d, absOut) {
			return fmt.Errorf("输出目录 %s 就是源目录，不覆盖原图", *out)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		px, fw, fh, err := engine.DecodePNG(b)
		if err != nil {
			return fmt.Errorf("%s: %v", f, err)
		}
		if *scale != 1 {
			nw, nh := max(1, int(float64(fw)**scale+0.5)), max(1, int(float64(fh)**scale+0.5))
			if px, err = engine.ResizeRGBA(px, fw, fh, nw, nh); err != nil {
				return err
			}
			fw, fh = nw, nh
		}
		if i == 0 {
			w, h = fw, fh
		} else if fw != w || fh != h {
			return fmt.Errorf("%s: 尺寸与首帧不一致", f)
		}
		frames[i] = px
	}
	seq, err := engine.FromRGBA(files, w, h, frames)
	if err != nil {
		return err
	}
	m := engine.NewMatter(seq, mp)
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for i, f := range files {
		px, info := m.Frame(i)
		dest := filepath.Join(*out, filepath.Base(f))
		if err := writePNG(dest, w, h, px); err != nil {
			return err
		}
		if i == 0 {
			fmt.Fprintf(os.Stderr, "底色 %s，底噪 %.1f，全透明 %.0f%%\n", info.BG, info.Noise, info.Clear*100)
		}
		fmt.Println(dest)
	}
	return nil
}
