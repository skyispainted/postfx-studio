package engine

import (
	"math"
	"sort"
)

func sortFloat64s(a []float64) { sort.Float64s(a) }

func init() {
	register(&LayerType{
		Type: "gild", Label: "鎏金质感", Group: "燃向",
		Help:       "把主体映射成暗部→主色→高光的金属渐变，并按轮廓加一层立体倒角；换三种颜色可做赤金 / 紫金 / 冰银",
		NewRecolor: func() Recolor { return &gildLayer{} },
		Params: []ParamSpec{
			{Key: "amount", Label: "金属化程度", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.75},
			{Key: "contrast", Label: "对比", Type: "float", Min: 0.5, Max: 2.5, Step: 0.01, Default: 1.35},
			{Key: "bevel", Label: "倒角高光", Type: "float", Min: 0, Max: 1.5, Step: 0.01, Default: 0.55},
			{Key: "bevel_size", Label: "倒角宽度", Type: "float", Min: 1, Max: 8, Step: 0.5, Default: 2.5},
			{Key: "dark", Label: "暗部", Type: "color", Default: "#4a1c02"},
			{Key: "color", Label: "主色", Type: "color", Default: "#f0a818"},
			{Key: "light", Label: "高光", Type: "color", Default: "#fff6c8"},
		},
	})
}

type gildLayer struct {
	p                 Params
	dark, mid, bright [3]float64
	shade             []float32 // -1 shadow .. +1 highlight from the bevel
	lo, hi            float64   // subject luminance range used for the gradient
}

func (g *gildLayer) RecolorPrepare(c *Context, p Params, _ *RNG) error {
	g.p = p
	g.dark, g.mid, g.bright = c.Color(p.S("dark")).V, c.Color(p.S("color")).V, c.Color(p.S("light")).V
	W, H := c.W, c.H
	// a rounded height field: distance inside the silhouette, capped
	d := signedEdgeDistance(c.Stable, W, H, 0.5)
	r := p.F("bevel_size")
	h := make([]float32, W*H)
	for k, v := range d {
		if v < 0 {
			x := math.Min(1, float64(-v)/r)
			h[k] = float32(math.Sin(x * math.Pi / 2))
		}
	}
	h = boxBlur3(h, W, H)
	// map the subject's own luminance range onto the gradient, so a bright
	// source does not land entirely in the pale highlight end
	var lums []float64
	for k, a := range c.Stable {
		if a > 0.5 {
			lums = append(lums, c.LumMean[k])
		}
	}
	g.lo, g.hi = 0, 1
	if len(lums) > 16 {
		sortFloat64s(lums)
		g.lo, g.hi = lums[len(lums)*4/100], lums[len(lums)*97/100]
		if g.hi-g.lo < 0.05 {
			g.lo, g.hi = 0, 1
		}
	}
	g.shade = make([]float32, W*H)
	// light from the upper left
	lx, ly := -0.6, -0.8
	for y := 1; y < H-1; y++ {
		for x := 1; x < W-1; x++ {
			k := y*W + x
			gx := float64(h[k+1] - h[k-1])
			gy := float64(h[k+W] - h[k-W])
			// surface normal ~ (-gx, -gy, 1); dot with the light direction
			s := (-gx*lx - gy*ly) * 2.2
			g.shade[k] = float32(max(-1, min(1, s)))
		}
	}
	return nil
}

func (g *gildLayer) Apply(c *Context, s *Surface, t float64) {
	amt := g.p.F("amount")
	if amt <= 0 {
		return
	}
	con := g.p.F("contrast")
	bev := g.p.F("bevel")
	inLight := len(s.A) == len(g.shade)
	for k := range s.A {
		if s.A[k] <= 0.002 {
			continue
		}
		r, gg, b := float64(s.R[k]), float64(s.G[k]), float64(s.B[k])
		l := 0.2126*r + 0.7152*gg + 0.0722*b
		l = clamp01((l - g.lo) / (g.hi - g.lo))
		l = clamp01(0.5 + (l-0.5)*con)
		if inLight {
			l = clamp01(l + bev*0.45*float64(g.shade[k]))
		}
		var m [3]float64
		if l < 0.6 {
			u := l / 0.6
			u = u * (2 - u)
			for ch := 0; ch < 3; ch++ {
				m[ch] = g.dark[ch] + (g.mid[ch]-g.dark[ch])*u
			}
		} else {
			u := (l - 0.6) / 0.4
			u = u * u * u
			for ch := 0; ch < 3; ch++ {
				m[ch] = g.mid[ch] + (g.bright[ch]-g.mid[ch])*u
			}
		}
		if inLight && g.shade[k] > 0 {
			hl := bev * float64(g.shade[k]) * float64(g.shade[k]) * 0.5
			for ch := 0; ch < 3; ch++ {
				m[ch] += (1 - m[ch]) * hl
			}
		}
		s.R[k] = float32(r + (m[0]-r)*amt)
		s.G[k] = float32(gg + (m[1]-gg)*amt)
		s.B[k] = float32(b + (m[2]-b)*amt)
		s.Lum[k] = s.LuminanceAt(k)
	}
}
