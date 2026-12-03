package engine

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// Background removal by colour, in the spirit of Photoshop's Select > Color
// Range: the user samples backdrop colours (and optionally colours to keep),
// a tolerance sets how far from a sample still counts as backdrop, and the
// result is previewed as a mask before it is applied to every frame.
//
// Two ways to turn "how close to the backdrop" into opacity:
//
//	unmix  physical un-mixing, obs = a*C + (1-a)*B solved per channel (the
//	       video-matting pipeline's key mode).  Keeps glow and particles
//	       semi-transparent instead of cutting them; best on a solid backdrop.
//	range  Photoshop-like: selection = 1 - ΔE/tolerance (CIELAB), opacity =
//	       1 - selection.  Works with several, unrelated backdrop colours.

// MatteParams are the matting controls; zero values are filled by Defaults.
type MatteParams struct {
	Mode        string   `json:"mode"`      // "range" (default) | "unmix"
	Samples     []string `json:"samples"`   // backdrop colours; empty = auto from the frame border
	Protect     []string `json:"protect"`   // colours that must stay opaque
	Fuzz        float64  `json:"fuzz"`      // range: ΔE tolerance; unmix: extra levels over the noise
	AutoNoise   *bool    `json:"autoNoise"` // unmix: add the backdrop's measured noise
	ProtectFuzz float64  `json:"protectFuzz"`
	Bias        float64  `json:"bias"` // >1 pushes partial coverage toward clear
	Despill     *bool    `json:"despill"`
	Subject     *bool    `json:"subject"` // keep only the main subject region
	Grow        float64  `json:"grow"`    // subject region margin, px
	Speck       int      `json:"speck"`   // drop isolated blobs smaller than this, px
	Choke       float64  `json:"choke"`   // >0 shrink, <0 expand the edge, px
	Feather     float64  `json:"feather"` // edge blur, px
	// Defringe (unmix only) removes the faint coloured ring that 4:2:0 video
	// leaves around the subject: chroma smeared onto the backdrop at the
	// backdrop's own brightness.  0 disables; default 1.
	Defringe *float64 `json:"defringe"`
}

func (p *MatteParams) defringe() float64 {
	if p.Defringe == nil {
		return 1
	}
	return max(0, *p.Defringe)
}

func boolOr(b *bool, d bool) bool {
	if b == nil {
		return d
	}
	return *b
}

// ParseMatte decodes matte parameters and fills defaults.
func ParseMatte(b []byte) (*MatteParams, error) {
	var p MatteParams
	if len(b) > 0 {
		if err := json.Unmarshal(b, &p); err != nil {
			return nil, fmt.Errorf("抠图参数无效: %v", err)
		}
	}
	if p.Mode == "" {
		p.Mode = "range"
	}
	if p.Mode != "unmix" && p.Mode != "range" {
		return nil, fmt.Errorf("mode 只能是 unmix 或 range")
	}
	if p.Bias <= 0 {
		p.Bias = 1.4
	}
	if p.Mode == "range" && p.Fuzz <= 0 {
		p.Fuzz = 40
	}
	if p.ProtectFuzz <= 0 {
		p.ProtectFuzz = 20
	}
	if p.Grow < 0 {
		p.Grow = 0
	}
	for _, s := range append(append([]string{}, p.Samples...), p.Protect...) {
		if _, err := parseHex(s); err != nil {
			return nil, fmt.Errorf("颜色 %q 无效", s)
		}
	}
	return &p, nil
}

// Matter mattes the frames of one sequence with one set of parameters.  The
// subject region is computed once over the whole loop, so it does not flicker.
type Matter struct {
	P        *MatteParams
	seq      *Sequence
	samples  [][3]float64
	protect  [][3]float64
	sampLab  [][3]float64
	protLab  [][3]float64
	ring     int
	gate     []float32
	frameBG  [][3]float64
	frameNz  []float64
	analysed []bool
}

func NewMatter(seq *Sequence, p *MatteParams) *Matter {
	m := &Matter{P: p, seq: seq, frameBG: make([][3]float64, seq.N),
		frameNz: make([]float64, seq.N), analysed: make([]bool, seq.N)}
	for _, s := range p.Samples {
		c, _ := parseHex(s)
		m.samples = append(m.samples, scale255(c))
	}
	for _, s := range p.Protect {
		c, _ := parseHex(s)
		m.protect = append(m.protect, scale255(c))
	}
	for _, c := range m.samples {
		m.sampLab = append(m.sampLab, toLab(c))
	}
	for _, c := range m.protect {
		m.protLab = append(m.protLab, toLab(c))
	}
	m.ring = max(2, int(math.Round(float64(min(seq.W, seq.H))/67)))
	if boolOr(p.Subject, true) {
		m.gate = m.subjectGate()
	}
	return m
}

func scale255(c [3]float64) [3]float64 {
	return [3]float64{math.Round(c[0] * 255), math.Round(c[1] * 255), math.Round(c[2] * 255)}
}

// MatteInfo describes what the matter found in one frame.
type MatteInfo struct {
	BG    string  `json:"bg"`    // the backdrop colour used (auto or first sample)
	Noise float64 `json:"noise"` // measured backdrop noise, levels
	Clear float64 `json:"clear"` // fraction of the frame made fully transparent
}

func hexOf(c [3]float64) string {
	return fmt.Sprintf("#%02x%02x%02x", clampByte(c[0]), clampByte(c[1]), clampByte(c[2]))
}

func clampByte(v float64) int { return int(max(0, min(255, math.Round(v)))) }

// ---- backdrop statistics from the frame border --------------------------------

func (m *Matter) borderPixels(px []uint8) [][3]float64 {
	W, H, r := m.seq.W, m.seq.H, m.ring
	var out [][3]float64
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if x >= r && x < W-r && y >= r && y < H-r {
				continue
			}
			k := 4 * (y*W + x)
			out = append(out, [3]float64{float64(px[k]), float64(px[k+1]), float64(px[k+2])})
		}
	}
	return out
}

func median3(ps [][3]float64) [3]float64 {
	var c [3]float64
	v := make([]float64, len(ps))
	for ch := 0; ch < 3; ch++ {
		for i, p := range ps {
			v[i] = p[ch]
		}
		sort.Float64s(v)
		n := len(v)
		if n%2 == 1 {
			c[ch] = v[n/2]
		} else {
			c[ch] = (v[n/2-1] + v[n/2]) / 2
		}
	}
	return c
}

func pct(v []float64, q float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return percentile(s, q)
}

func chebyshev(a, b [3]float64) float64 {
	return max(math.Abs(a[0]-b[0]), math.Abs(a[1]-b[1]), math.Abs(a[2]-b[2]))
}

// backdrop returns (auto backdrop colour, noise vs the backdrops in use).
func (m *Matter) backdrop(i int) ([3]float64, float64) {
	if m.analysed[i] {
		return m.frameBG[i], m.frameNz[i]
	}
	ring := m.borderPixels(m.seq.Pix[i])
	// drop the 10% of the border that deviates most (subject touching the edge)
	med := median3(ring)
	d := make([]float64, len(ring))
	for k, p := range ring {
		d[k] = chebyshev(p, med)
	}
	thr := pct(d, 90)
	var kept [][3]float64
	for k, p := range ring {
		if d[k] <= thr {
			kept = append(kept, p)
		}
	}
	B := median3(kept)
	bs := m.samples
	if len(bs) == 0 {
		bs = [][3]float64{B}
	}
	nd := make([]float64, len(kept))
	for k, p := range kept {
		best := math.Inf(1)
		for _, b := range bs {
			best = min(best, chebyshev(p, b))
		}
		nd[k] = best
	}
	m.frameBG[i], m.frameNz[i], m.analysed[i] = B, pct(nd, 99), true
	return B, m.frameNz[i]
}

// ---- colour science -----------------------------------------------------------

var srgbLin = func() [256]float64 {
	var t [256]float64
	for i := range t {
		c := float64(i) / 255
		if c <= 0.04045 {
			t[i] = c / 12.92
		} else {
			t[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return t
}()

func linOf(v float64) float64 {
	i := int(max(0, min(255, math.Round(v))))
	return srgbLin[i]
}

func labF(t float64) float64 {
	if t > 216.0/24389 {
		return math.Cbrt(t)
	}
	return (24389.0/27*t + 16) / 116
}

// toLab converts 0..255 sRGB to CIELAB (D65).
func toLab(c [3]float64) [3]float64 {
	r, g, b := linOf(c[0]), linOf(c[1]), linOf(c[2])
	x := (0.4124*r + 0.3576*g + 0.1805*b) / 0.95047
	y := 0.2126*r + 0.7152*g + 0.0722*b
	z := (0.0193*r + 0.1192*g + 0.9505*b) / 1.08883
	fx, fy, fz := labF(x), labF(y), labF(z)
	return [3]float64{116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)}
}

func dE(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

func neutral(b [3]float64) bool { return max(b[0], b[1], b[2])-min(b[0], b[1], b[2]) < 12 }

// despill clamps the backdrop's dominant channel to the average of the other
// two (the max limiter turns yellow glow olive on a green key).
func despill(c, b [3]float64) [3]float64 {
	if neutral(b) {
		return c
	}
	k := 0
	if b[1] > b[k] {
		k = 1
	}
	if b[2] > b[k] {
		k = 2
	}
	o1, o2 := (k+1)%3, (k+2)%3
	c[k] = min(c[k], (c[o1]+c[o2])*0.5)
	return c
}

// ---- per-frame alpha ----------------------------------------------------------

// rawAlpha is the opacity before the subject gate, plus which backdrop each
// pixel was measured against.
//
// It returns two opacities: `a` is what the colour is un-mixed with (the
// physical coverage), `out` is what is written (a after defringe).  They are
// the same slice when defringe is off.
func (m *Matter) rawAlpha(i int) ([]float32, []float32, []uint8, [][3]float64) {
	W, H := m.seq.W, m.seq.H
	px := m.seq.Pix[i]
	B, noise := m.backdrop(i)
	bs := m.samples
	if len(bs) == 0 {
		bs = [][3]float64{B}
	}
	bl := m.sampLab
	if len(m.samples) == 0 {
		bl = [][3]float64{toLab(B)}
	}
	p := m.P
	if p.Mode == "unmix" {
		n := p.Fuzz
		if boolOr(p.AutoNoise, true) {
			n += noise
		}
		noise = n
	}
	a := make([]float32, W*H)
	out := a
	df := 0.0
	if p.Mode == "unmix" {
		df = p.defringe()
	}
	if df > 0 {
		out = make([]float32, W*H)
	}
	idx := make([]uint8, W*H)
	for k := 0; k < W*H; k++ {
		c := [3]float64{float64(px[4*k]), float64(px[4*k+1]), float64(px[4*k+2])}
		var alpha float64
		var cl [3]float64
		needLab := p.Mode == "range" || len(m.protect) > 0
		if needLab {
			cl = toLab(c)
		}
		if p.Mode == "unmix" {
			alpha = math.Inf(1)
			for j, b := range bs {
				kk := 0.0
				for ch := 0; ch < 3; ch++ {
					d := c[ch] - b[ch]
					room := b[ch]
					if d > 0 {
						room = 255 - b[ch]
					}
					// A channel the key leaves nearly empty (R=14 on green)
					// has almost no room to move: a few levels of codec noise
					// there would read as half opacity and leave speckle all
					// over the backdrop.  Never measure against less room
					// than minRoom.
					room = math.Max(room, minRoom)
					v := (math.Abs(d) - noise) / math.Max(room-noise, 1)
					kk = math.Max(kk, v)
				}
				kk = clamp01(kk)
				if kk < alpha {
					alpha, idx[k] = kk, uint8(j)
				}
			}
		} else {
			sel := 0.0
			best := math.Inf(1)
			for j, b := range bl {
				e := dE(cl, b)
				if e < best {
					best, idx[k] = e, uint8(j)
				}
				sel = math.Max(sel, clamp01(1-e/p.Fuzz))
			}
			alpha = 1 - sel
		}
		protect := 0.0
		for _, pr := range m.protLab {
			protect = math.Max(protect, clamp01(1-dE(cl, pr)/p.ProtectFuzz))
		}
		alpha = math.Max(alpha, protect)
		a[k] = float32(alpha)
		if df > 0 {
			// Real light changes brightness; a 4:2:0 fringe only changes
			// chroma.  Weak coverage counts only as far as luminance backs it
			// up; strong coverage (an actual chroma departure) is kept.
			b := bs[idx[k]]
			dY := math.Abs(lumaOf(c) - lumaOf(b))
			byLuma := clamp01((dY - noise) / (8 * df))
			byChroma := smoothstep01((alpha - 0.15*df) / (0.25 * df))
			out[k] = float32(math.Max(alpha*math.Max(byLuma, byChroma), protect))
		}
	}
	if p.Speck > 0 {
		dropSpecks(out, W, H, 0.02, p.Speck)
		if df > 0 {
			for k := range a {
				if out[k] == 0 {
					a[k] = 0
				}
			}
		}
	}
	return a, out, idx, bs
}

func lumaOf(c [3]float64) float64 { return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2] }

// minRoom is the least headroom a channel is measured against in unmix mode.
const minRoom = 64

// ---- connected components -----------------------------------------------------

// components labels the 8-connected regions of mask; returns labels (0 = none)
// and each label's pixel count (index 0 unused).
func components(mask []bool, W, H int) ([]int32, []int) {
	lab := make([]int32, W*H)
	sizes := []int{0}
	stack := make([]int, 0, 1024)
	for s := range mask {
		if !mask[s] || lab[s] != 0 {
			continue
		}
		id := int32(len(sizes))
		sizes = append(sizes, 0)
		stack = append(stack[:0], s)
		lab[s] = id
		for len(stack) > 0 {
			k := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			sizes[id]++
			x, y := k%W, k/W
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					xx, yy := x+dx, y+dy
					if xx < 0 || yy < 0 || xx >= W || yy >= H {
						continue
					}
					q := yy*W + xx
					if mask[q] && lab[q] == 0 {
						lab[q] = id
						stack = append(stack, q)
					}
				}
			}
		}
	}
	return lab, sizes
}

func dropSpecks(a []float32, W, H int, thr float32, minSize int) {
	mask := make([]bool, len(a))
	for k, v := range a {
		mask[k] = v > thr
	}
	lab, sizes := components(mask, W, H)
	for k, l := range lab {
		if l != 0 && sizes[l] < minSize {
			a[k] = 0
		}
	}
}

// fillHoles sets every background pixel not reachable from the border.
func fillHoles(mask []bool, W, H int) {
	outside := make([]bool, len(mask))
	stack := []int{}
	push := func(k int) {
		if !mask[k] && !outside[k] {
			outside[k] = true
			stack = append(stack, k)
		}
	}
	for x := 0; x < W; x++ {
		push(x)
		push((H-1)*W + x)
	}
	for y := 0; y < H; y++ {
		push(y * W)
		push(y*W + W - 1)
	}
	for len(stack) > 0 {
		k := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := k%W, k/W
		if x > 0 {
			push(k - 1)
		}
		if x < W-1 {
			push(k + 1)
		}
		if y > 0 {
			push(k - W)
		}
		if y < H-1 {
			push(k + W)
		}
	}
	for k := range mask {
		if !outside[k] {
			mask[k] = true
		}
	}
}

func boxMax(src []float32, W, H, r int) []float32 {
	return invert32(boxMin(invert32(src), W, H, r))
}

// subjectGate is a soft region around the subject, unioned over every frame:
// each frame keeps its blobs of at least 5% of its largest, holes are filled,
// and the union is grown by Grow px and softened so it adds no hard edge.
func (m *Matter) subjectGate() []float32 {
	W, H := m.seq.W, m.seq.H
	union := make([]bool, W*H)
	for i := 0; i < m.seq.N; i++ {
		_, a, _, _ := m.rawAlpha(i)
		mask := make([]bool, W*H)
		for k, v := range a {
			mask[k] = v > 0.1
		}
		lab, sizes := components(mask, W, H)
		largest := 0
		for _, s := range sizes[1:] {
			largest = max(largest, s)
		}
		keep := max(m.P.Speck, int(math.Ceil(0.05*float64(largest))))
		for k, l := range lab {
			if l != 0 && sizes[l] >= keep {
				union[k] = true
			}
		}
	}
	fillHoles(union, W, H)
	g := make([]float32, W*H)
	for k, v := range union {
		if v {
			g[k] = 1
		}
	}
	if r := int(math.Round(m.P.Grow)); r > 0 {
		g = boxMax(g, W, H, r)
	}
	g = Gauss32(g, H, W, math.Max(1, m.P.Grow/3))
	for k := range g {
		g[k] = float32(clamp01(float64(g[k]) * 2))
	}
	return g
}

// Frame mattes frame i into straight RGBA.
func (m *Matter) Frame(i int) ([]uint8, MatteInfo) {
	W, H := m.seq.W, m.seq.H
	px := m.seq.Pix[i]
	a, aOut, idx, bs := m.rawAlpha(i)
	if m.gate != nil {
		for k := range a {
			a[k] *= m.gate[k]
			if len(aOut) > 0 && &aOut[0] != &a[0] {
				aOut[k] *= m.gate[k]
			}
		}
	}
	p := m.P
	ds := boolOr(p.Despill, true)
	// colour
	rgb := make([][3]float64, W*H)
	for k := range a {
		c := [3]float64{float64(px[4*k]), float64(px[4*k+1]), float64(px[4*k+2])}
		b := bs[idx[k]]
		al := float64(a[k])
		if p.Mode == "unmix" {
			cd, bd := c, b
			if ds {
				cd, bd = despill(c, b), despill(b, b)
			}
			if al < 1e-3 {
				rgb[k] = cd
				continue
			}
			for ch := 0; ch < 3; ch++ {
				pre := math.Max(cd[ch]-(1-al)*bd[ch], 0)
				rgb[k][ch] = math.Min(pre/math.Max(al, 1e-3), 255)
			}
		} else {
			if ds {
				d := despill(c, b)
				for ch := 0; ch < 3; ch++ {
					c[ch] += (d[ch] - c[ch]) * (1 - al)
				}
			}
			rgb[k] = c
		}
	}
	// opacity shaping
	out := make([]float32, W*H)
	for k, v := range aOut {
		out[k] = float32(math.Pow(float64(v), p.Bias))
	}
	if r := int(math.Round(math.Abs(p.Choke))); r > 0 {
		if p.Choke > 0 {
			out = boxMin(out, W, H, r)
		} else {
			out = boxMax(out, W, H, r)
		}
	}
	if p.Feather > 0 {
		out = Gauss32(out, H, W, p.Feather)
	}
	res := make([]uint8, 4*W*H)
	clear := 0
	for k, v := range out {
		al := clampByte(float64(v) * 255)
		if al == 0 {
			clear++
			continue
		}
		res[4*k] = uint8(clampByte(rgb[k][0]))
		res[4*k+1] = uint8(clampByte(rgb[k][1]))
		res[4*k+2] = uint8(clampByte(rgb[k][2]))
		res[4*k+3] = uint8(al)
	}
	B, noise := m.backdrop(i)
	info := MatteInfo{BG: hexOf(B), Noise: math.Round(noise*10) / 10, Clear: float64(clear) / float64(W*H)}
	if len(m.samples) > 0 {
		info.BG = hexOf(m.samples[0])
	}
	return res, info
}

// Mask renders frame i's final opacity as an opaque grey image (white = kept).
func (m *Matter) Mask(i int) []uint8 {
	f, _ := m.Frame(i)
	out := make([]uint8, len(f))
	for k := 0; k < len(f)/4; k++ {
		v := f[4*k+3]
		out[4*k], out[4*k+1], out[4*k+2], out[4*k+3] = v, v, v, 255
	}
	return out
}
