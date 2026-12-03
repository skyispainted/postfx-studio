package engine

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Sequence is a looping RGBA title: N frames of W×H straight-alpha pixels.
type Sequence struct {
	W, H, N int
	Names   []string
	Pix     [][]uint8 // NRGBA, 4 bytes per pixel

	an *Analysis
}

// DecodePNGs builds a sequence from encoded PNG files, in the order given.
func DecodePNGs(names []string, data [][]byte) (*Sequence, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("没有 PNG 帧")
	}
	s := &Sequence{N: len(data), Names: names}
	for i, b := range data {
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("%s: %v", names[i], err)
		}
		r := img.Bounds()
		if i == 0 {
			s.W, s.H = r.Dx(), r.Dy()
		} else if r.Dx() != s.W || r.Dy() != s.H {
			return nil, fmt.Errorf("%s: 尺寸 %dx%d 与首帧 %dx%d 不一致", names[i], r.Dx(), r.Dy(), s.W, s.H)
		}
		s.Pix = append(s.Pix, toNRGBA(img))
	}
	return s, nil
}

func toNRGBA(img image.Image) []uint8 {
	r := img.Bounds()
	if n, ok := img.(*image.NRGBA); ok && n.Stride == 4*r.Dx() {
		return n.Pix
	}
	n := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	if _, ok := img.(*image.NRGBA64); ok {
		draw.Draw(n, n.Bounds(), img, r.Min, draw.Src)
		return n.Pix
	}
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			n.Set(x, y, color.NRGBAModel.Convert(img.At(r.Min.X+x, r.Min.Y+y)))
		}
	}
	return n.Pix
}

// FrameFiles lists the frame PNGs of a directory listing the way
// postfx_title.load does: *.png not starting with "_", natural order.
func FrameFiles(names []string) []string {
	var out []string
	for _, n := range names {
		b := filepath.Base(n)
		if strings.HasPrefix(b, "_") || !strings.EqualFold(filepath.Ext(b), ".png") {
			continue
		}
		out = append(out, n)
	}
	sort.SliceStable(out, func(i, j int) bool { return naturalLess(filepath.Base(out[i]), filepath.Base(out[j])) })
	return out
}

var digitsRe = regexp.MustCompile(`\d+`)

func naturalLess(a, b string) bool {
	ka, kb := naturalKey(a), naturalKey(b)
	for i := 0; i < len(ka) && i < len(kb); i++ {
		x, y := ka[i], kb[i]
		if x.isNum != y.isNum {
			// python compares int with str -> TypeError; keep a stable order
			return x.isNum
		}
		if x.isNum {
			if x.n != y.n {
				return x.n < y.n
			}
		} else if x.s != y.s {
			return x.s < y.s
		}
	}
	return len(ka) < len(kb)
}

type keyPart struct {
	isNum bool
	n     int64
	s     string
}

func naturalKey(s string) []keyPart {
	var out []keyPart
	last := 0
	for _, m := range digitsRe.FindAllStringIndex(s, -1) {
		out = append(out, keyPart{s: s[last:m[0]]})
		n, _ := strconv.ParseInt(s[m[0]:m[1]], 10, 64)
		out = append(out, keyPart{isNum: true, n: n})
		last = m[1]
	}
	return append(out, keyPart{s: s[last:]})
}

// Frame is one frame in the float form the effects work on.
type Frame struct {
	R, G, B, A []float32
	Lum        []float64
}

func (s *Sequence) Frame(i int) *Frame {
	n := s.W * s.H
	f := &Frame{R: make([]float32, n), G: make([]float32, n), B: make([]float32, n),
		A: make([]float32, n), Lum: make([]float64, n)}
	p := s.Pix[i]
	for k := 0; k < n; k++ {
		r := float32(p[4*k]) / 255
		g := float32(p[4*k+1]) / 255
		b := float32(p[4*k+2]) / 255
		f.R[k], f.G[k], f.B[k] = r, g, b
		f.A[k] = float32(p[4*k+3]) / 255
		f.Lum[k] = float64(r)*0.2126 + float64(g)*0.7152 + float64(b)*0.0722
	}
	return f
}

// Analysis is everything derived from the whole sequence once.
type Analysis struct {
	Stable             []float32 // mean alpha over the loop
	LumMean            []float64
	BX0, BX1, BY0, BY1 int
	Tint               [3]float64 // the set's own accent colour (auto)

	flareMap []float64
}

func (s *Sequence) Analysis() *Analysis {
	if s.an != nil {
		return s.an
	}
	n := s.W * s.H
	an := &Analysis{Stable: make([]float32, n), LumMean: make([]float64, n)}
	sumA := make([]float32, n)
	for i := 0; i < s.N; i++ {
		f := s.Frame(i)
		for k := 0; k < n; k++ {
			sumA[k] += f.A[k]
			an.LumMean[k] += f.Lum[k]
		}
	}
	N := float64(s.N)
	for k := 0; k < n; k++ {
		an.Stable[k] = float32(float64(sumA[k]) / N)
		an.LumMean[k] /= N
	}
	an.BX0, an.BY0, an.BX1, an.BY1 = s.W, s.H, -1, -1
	for y := 0; y < s.H; y++ {
		for x := 0; x < s.W; x++ {
			if an.Stable[y*s.W+x] > 0.05 {
				an.BX0, an.BX1 = min(an.BX0, x), max(an.BX1, x)
				an.BY0, an.BY1 = min(an.BY0, y), max(an.BY1, y)
			}
		}
	}
	if an.BX1 < 0 { // nothing opaque: whole canvas
		an.BX0, an.BY0, an.BX1, an.BY1 = 0, 0, s.W-1, s.H-1
	}
	an.Tint = s.autoTint()
	s.an = an
	return an
}

// autoTint == postfx_title.tint_of.
func (s *Sequence) autoTint() [3]float64 {
	var acc [3]float64
	var wsum float32
	step := s.N / 8
	if step < 1 {
		step = 1
	}
	n := s.W * s.H
	w := make([]float32, n)
	for i := 0; i < s.N; i += step {
		f := s.Frame(i)
		var cs [3]float32
		for k := 0; k < n; k++ {
			r, g, b := f.R[k], f.G[k], f.B[k]
			mx := max(r, g, b)
			sat := mx - min(r, g, b)
			var m float32
			if f.A[k] > 0.8 {
				m = 1
			}
			w[k] = m * (sat + 0.02) * mx
			cs[0] += r * w[k]
			cs[1] += g * w[k]
			cs[2] += b * w[k]
		}
		for c := 0; c < 3; c++ {
			acc[c] += float64(cs[c])
		}
		wsum += pairwiseSum32(w)
	}
	den := float64(wsum)
	if !(wsum >= 1e-6) {
		den = 1e-6
	}
	var c [3]float64
	for i := range c {
		c[i] = acc[i] / den
	}
	mx := max(c[0], c[1], c[2])
	if !(mx >= 1e-6) {
		mx = 1e-6
	}
	var t [3]float64
	for i := range c {
		t[i] = 0.55*(c[i]/mx) + 0.45
	}
	return t
}

// FlareMap == gaussian_filter(stable * lums.mean(0), 3.0).
func (s *Sequence) FlareMap() []float64 {
	an := s.Analysis()
	if an.flareMap == nil {
		src := make([]float64, len(an.Stable))
		for k := range src {
			src[k] = float64(an.Stable[k]) * an.LumMean[k]
		}
		an.flareMap = Gauss64(src, s.H, s.W, 3.0)
	}
	return an.flareMap
}

// FromRGBA builds a sequence from already decoded straight-alpha frames.
func FromRGBA(names []string, w, h int, frames [][]uint8) (*Sequence, error) {
	if len(frames) == 0 {
		return nil, fmt.Errorf("没有帧")
	}
	s := &Sequence{W: w, H: h, N: len(frames), Names: names}
	for i, f := range frames {
		if len(f) != 4*w*h {
			return nil, fmt.Errorf("第 %d 帧大小 %d 字节，应为 %d", i+1, len(f), 4*w*h)
		}
		s.Pix = append(s.Pix, f)
	}
	return s, nil
}

// DecodePNG decodes one PNG into straight RGBA.
func DecodePNG(b []byte) ([]uint8, int, int, error) {
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, 0, 0, err
	}
	r := img.Bounds()
	return toNRGBA(img), r.Dx(), r.Dy(), nil
}
