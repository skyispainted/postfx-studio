package engine

import (
	"math"
	"sort"
)

// The six effects of postfx_title.py, one layer each.  Every formula keeps
// the reference's operation order and numpy precision (float32 vs float64),
// so the built-in presets reproduce its frames pixel for pixel.  Comments
// quote the Python they port.

func init() {
	register(&LayerType{
		Type: "sweep", Label: "扫光", Help: "斜向光带周期性扫过主体",
		Group: "基础光效",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.7},
			{Key: "count", Label: "每圈次数", Type: "int", Min: 1, Max: 6, Step: 1, Default: 1},
			{Key: "width", Label: "光带宽度", Type: "float", Min: 1, Max: 60, Step: 0.5, Default: 9},
			{Key: "slope", Label: "倾斜", Type: "float", Min: -3, Max: 3, Step: 0.05, Default: 0.45, Help: "光带方向 u = x + 倾斜·y"},
			{Key: "travel", Label: "扫过占比", Type: "float", Min: 0.05, Max: 1, Step: 0.01, Default: 0.5, Help: "每个周期里光带移动所占的时间比例，其余时间静止"},
			{Key: "trail", Label: "拖尾", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 0.5},
			{Key: "color", Label: "颜色", Type: "color", Default: "#ffffff"},
		},
		New: func() Layer { return &sweepLayer{} },
	})
	register(&LayerType{
		Type: "rim", Label: "边缘光", Help: "主体上沿的一圈亮边",
		Group: "基础光效",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.35},
			{Key: "offset", Label: "厚度", Type: "int", Min: 1, Max: 8, Step: 1, Default: 2, Help: "向下错开的像素数"},
			{Key: "blur", Label: "柔化", Type: "float", Min: 0, Max: 4, Step: 0.1, Default: 0.6},
			{Key: "flicker", Label: "闪烁", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.2},
			{Key: "color", Label: "颜色", Type: "color", Default: "hi"},
		},
		New: func() Layer { return &rimLayer{} },
	})
	register(&LayerType{
		Type: "glow", Label: "外发光", Help: "主体周围的柔光，随循环呼吸",
		Group: "基础光效",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.28},
			{Key: "radius", Label: "半径", Type: "float", Min: 0.5, Max: 20, Step: 0.1, Default: 3.5},
			{Key: "wide", Label: "外圈强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.1},
			{Key: "wide_radius", Label: "外圈半径", Type: "float", Min: 1, Max: 40, Step: 0.5, Default: 10},
			{Key: "pulse", Label: "呼吸", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.22},
			{Key: "inner", Label: "主体内压暗", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.6, Help: "主体不透明处少加发光"},
			{Key: "color", Label: "颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &glowLayer{} },
	})
	register(&LayerType{
		Type: "sparkles", Label: "闪点", Help: "主体亮处随机闪烁的小星",
		Group: "基础光效",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 0, Max: 80, Step: 1, Default: 11},
			{Key: "brightness", Label: "亮度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 1.1},
			{Key: "size_min", Label: "大小下限", Type: "float", Min: 0.2, Max: 5, Step: 0.05, Default: 0.7},
			{Key: "size_max", Label: "大小上限", Type: "float", Min: 0.2, Max: 5, Step: 0.05, Default: 1.2},
			{Key: "ray_min", Label: "光芒下限", Type: "float", Min: 0, Max: 40, Step: 0.5, Default: 4},
			{Key: "ray_max", Label: "光芒上限", Type: "float", Min: 0, Max: 40, Step: 0.5, Default: 11},
			{Key: "diag", Label: "斜向光芒", Type: "float", Min: 0, Max: 1, Step: 0.05, Default: 0.5},
			{Key: "speed", Label: "最快闪烁(次/圈)", Type: "int", Min: 1, Max: 8, Step: 1, Default: 3},
			{Key: "sharp", Label: "闪烁锐度", Type: "float", Min: 1, Max: 12, Step: 0.5, Default: 4, Help: "越大越短促"},
			{Key: "threshold", Label: "取点亮度分位", Type: "float", Min: 0, Max: 99, Step: 1, Default: 70},
			{Key: "color", Label: "颜色", Type: "color", Default: "hi"},
		},
		New: func() Layer { return &sparkleLayer{} },
	})
	register(&LayerType{
		Type: "motes", Label: "上升光尘", Help: "从下往上飘的光点",
		Group: "基础光效",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 0, Max: 150, Step: 1, Default: 20},
			{Key: "brightness", Label: "亮度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 0.9},
			{Key: "size_min", Label: "大小下限", Type: "float", Min: 0.2, Max: 5, Step: 0.05, Default: 0.5},
			{Key: "size_max", Label: "大小上限", Type: "float", Min: 0.2, Max: 5, Step: 0.05, Default: 1.1},
			{Key: "above", Label: "上方余量", Type: "float", Min: 0, Max: 100, Step: 1, Default: 18},
			{Key: "below", Label: "下方余量", Type: "float", Min: 0, Max: 100, Step: 1, Default: 14},
			{Key: "sway", Label: "左右摆动", Type: "float", Min: 1, Max: 20, Step: 0.5, Default: 4},
			{Key: "speed", Label: "最快上升(次/圈)", Type: "int", Min: 1, Max: 6, Step: 1, Default: 2},
			{Key: "color", Label: "颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &moteLayer{} },
	})
	register(&LayerType{
		Type: "flare", Label: "星芒", Help: "最亮处的十字星芒，随扫光经过渐入渐出",
		Group: "基础光效",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 0, Max: 6, Step: 1, Default: 1},
			{Key: "length", Label: "光芒长度", Type: "float", Min: 4, Max: 120, Step: 1, Default: 26},
			{Key: "follow", Label: "跟随扫光", Type: "layer", Of: "sweep", Default: "sweep", Help: "空 = 不跟随，按「出现时机」"},
			{Key: "phase", Label: "出现时机", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.25, Help: "不跟随扫光时，在循环的哪个位置最亮"},
			{Key: "fade", Label: "渐入渐出", Type: "float", Min: 0.01, Max: 0.5, Step: 0.005, Default: 0.075, Help: "半程时长，占整圈的比例"},
			{Key: "brightness", Label: "亮度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 0.95},
			{Key: "streak", Label: "横向拖光", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 0.35},
			{Key: "color", Label: "颜色", Type: "color", Default: "hi"},
			{Key: "streak_color", Label: "拖光颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &flareLayer{} },
	})
}

// ---- sweep -----------------------------------------------------------------

type sweepLayer struct {
	p      Params
	du     []float32
	timing SweepTiming
	color  Color
}

func (s *sweepLayer) Prepare(c *Context, p Params, _ *RNG) error {
	s.p = p
	s.color = c.Color(p.S("color"))
	slope, bw := p.F("slope"), p.F("width")
	// diag_u = (arange(W)[None, :] + 0.45 * arange(H)[:, None]).astype(float32)
	s.du = make([]float32, c.W*c.H)
	umin, umax := math.Inf(1), math.Inf(-1)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			u := float32(float64(x) + slope*float64(y))
			s.du[y*c.W+x] = u
			umin, umax = math.Min(umin, float64(u)), math.Max(umax, float64(u))
		}
	}
	s.timing = SweepTiming{Count: p.I("count"), Slope: slope, Travel: p.F("travel"),
		Start: umin - 3*bw, Span: umax - umin + 6*bw}
	return nil
}

func (s *sweepLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	p := s.p
	n, bw, str, trail := s.timing.Count, p.F("width"), p.F("strength"), p.F("trail")
	bw32, off32, tw32, tr32 := float32(bw), float32(2.2*bw), float32(bw*0.35), float32(trail)
	for k := 0; k < n; k++ {
		ph := math.Mod(t*float64(n)+float64(k)/float64(n), 1.0)
		prog := ph / s.timing.Travel
		if prog > 1.0 {
			continue
		}
		cc := float32(s.timing.Start + s.timing.Span*prog)
		for j, a := range f.A {
			if a == 0 {
				continue
			}
			d := s.du[j] - cc
			q := d / bw32
			band := Exp32(-(q * q))
			q = (d + off32) / tw32
			band += tr32 * Exp32(-(q * q))
			v := float64(band*a) * (0.35 + 0.65*f.Lum[j]) * str
			for ch := 0; ch < 3; ch++ {
				L.add(j, ch, v*s.color.V[ch])
			}
		}
	}
}

// ---- rim -------------------------------------------------------------------

type rimLayer struct {
	p     Params
	color Color
	base  float64
}

func (r *rimLayer) Prepare(c *Context, p Params, _ *RNG) error {
	r.p, r.color = p, c.Color(p.S("color"))
	r.base = decimal(1 - p.F("flicker"))
	return nil
}

func (r *rimLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	W, H := c.W, c.H
	off := r.p.I("offset")
	// above = roll(a, off, axis=0); above[:off] = 0; rim = clip(a-above,0,1)*a
	rim := make([]float32, W*H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			k := y*W + x
			var above float32
			if y >= off {
				above = f.A[k-off*W]
			}
			rim[k] = max(0, min(1, f.A[k]-above)) * f.A[k]
		}
	}
	if b := r.p.F("blur"); b > 1e-15 {
		rim = Gauss32(rim, H, W, b)
	}
	str32 := float32(r.p.F("strength"))
	flick := r.base + r.p.F("flicker")*math.Sin(tau*t)
	for k, v := range rim {
		if v == 0 {
			continue
		}
		x := float64(v*str32) * flick
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, x*r.color.V[ch])
		}
	}
}

// ---- glow ------------------------------------------------------------------

type glowLayer struct {
	p     Params
	color Color
}

func (g *glowLayer) Prepare(c *Context, p Params, _ *RNG) error {
	g.p, g.color = p, c.Color(p.S("color"))
	return nil
}

func (g *glowLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	p := g.p
	str, wide := p.F("strength"), p.F("wide")
	if str == 0 && wide == 0 {
		return
	}
	// src = a * (0.3 + 0.7 * lum)
	src := make([]float64, len(f.A))
	for k, a := range f.A {
		src[k] = float64(a) * (0.3 + 0.7*f.Lum[k])
	}
	gl := Gauss64(src, c.H, c.W, p.F("radius"))
	for k := range gl {
		gl[k] *= str
	}
	if wide > 0 {
		g2 := Gauss64(src, c.H, c.W, p.F("wide_radius"))
		for k := range gl {
			gl[k] += g2[k] * wide
		}
	}
	pulse := 1.0 + p.F("pulse")*math.Sin(tau*t)
	in32 := float32(p.F("inner"))
	for k, v := range gl {
		x := v * pulse * float64(1.0-in32*f.A[k])
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, x*g.color.V[ch])
		}
	}
}

// ---- sparkles --------------------------------------------------------------

type sparkle struct {
	x, y, ph, size, ray float64
	k                   int64
}

type sparkleLayer struct {
	p     Params
	color Color
	sp    []sparkle
}

func (s *sparkleLayer) Prepare(c *Context, p Params, rng *RNG) error {
	s.p, s.color = p, c.Color(p.S("color"))
	W, H := c.W, c.H
	// score = gaussian_filter((stable > 0.85) * (lums.mean(0) ** 2), 1.0)
	src := make([]float64, W*H)
	var vals []float64
	for k := range src {
		if c.Stable[k] > 0.85 {
			src[k] = c.LumMean[k] * c.LumMean[k]
		}
	}
	score := Gauss64(src, H, W, 1.0)
	for k := range src {
		if c.Stable[k] > 0.85 {
			vals = append(vals, score[k])
		}
	}
	var cand []int
	if len(vals) > 0 {
		thr := percentile(vals, p.F("threshold"))
		for k, v := range score {
			if v > thr {
				cand = append(cand, k)
			}
		}
	} else {
		for k, v := range c.Stable {
			if v > 0.5 {
				cand = append(cand, k)
			}
		}
	}
	s.sp = nil
	if len(cand) == 0 {
		return nil
	}
	picks := rng.ChoiceNoReplace(len(cand), min(p.I("count"), len(cand)))
	for _, pi := range picks {
		k := cand[pi]
		sp := sparkle{y: float64(k / W), x: float64(k % W)}
		sp.k = rng.Integers(1, int64(p.I("speed"))+1)
		sp.ph = rng.Random()
		sp.size = rng.Uniform(p.F("size_min"), p.F("size_max"))
		sp.ray = rng.Uniform(p.F("ray_min"), p.F("ray_max"))
		s.sp = append(s.sp, sp)
	}
	return nil
}

func (s *sparkleLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	sharp, bright, diag := s.p.F("sharp"), s.p.F("brightness"), s.p.F("diag")
	for _, sp := range s.sp {
		b := powCR(math.Max(0.0, math.Sin(tau*(float64(sp.k)*t+sp.ph))), sharp)
		if b > 0.01 {
			col := s.color.MulStrong(b).MulWeak(bright)
			stamp(L, Coord{V: sp.x}, Coord{V: sp.y}, col.V, sp.size,
				Coord{V: sp.ray * b, Strong: true}, 0.55, diag)
		}
	}
}

// percentile == np.percentile(vals, q) with the default 'linear' method.
func percentile(vals []float64, q float64) float64 {
	v := append([]float64(nil), vals...)
	sort.Float64s(v)
	n := len(v)
	vi := float64(n-1) * (q / 100)
	if vi >= float64(n-1) {
		return v[n-1]
	}
	if vi < 0 {
		return v[0]
	}
	prev := math.Floor(vi)
	a, b := v[int(prev)], v[int(prev)+1]
	g := vi - prev
	d := b - a
	if g >= 0.5 {
		return b - d*(1-g)
	}
	return a + d*g
}

// ---- motes -----------------------------------------------------------------

type mote struct {
	x, ph, amp, ph2, size, b float64
	k, m                     int64
}

type moteLayer struct {
	p        Params
	color    Color
	mo       []mote
	top, bot Coord
}

func (m *moteLayer) Prepare(c *Context, p Params, rng *RNG) error {
	m.p, m.color = p, c.Color(p.S("color"))
	m.mo = nil
	for j := 0; j < p.I("count"); j++ {
		var o mote
		o.x = rng.Uniform(float64(c.BX0), float64(c.BX1))
		o.k = rng.Integers(1, int64(p.I("speed"))+1)
		o.ph = rng.Random()
		o.amp = rng.Uniform(1, p.F("sway"))
		o.m = rng.Integers(1, 3)
		o.ph2 = rng.Random()
		o.size = rng.Uniform(p.F("size_min"), p.F("size_max"))
		o.b = rng.Uniform(0.4, 1.0)
		m.mo = append(m.mo, o)
	}
	// rise_top, rise_bot = max(2.0, by0 - 18.0), min(H - 2.0, by1 + 14.0)
	// (by0 - 18.0 is a numpy float64; 2.0 and H - 2.0 are Python floats)
	m.top = Coord{V: 2.0}
	if v := float64(c.BY0) - p.F("above"); v > 2.0 {
		m.top = Coord{V: v, Strong: true}
	}
	m.bot = Coord{V: float64(c.H) - 2.0}
	if v := float64(c.BY1) + p.F("below"); v < m.bot.V {
		m.bot = Coord{V: v, Strong: true}
	}
	return nil
}

func (m *moteLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	bright := m.p.F("brightness")
	for _, o := range m.mo {
		fr := math.Mod(float64(o.k)*t+o.ph, 1.0)
		y := Coord{V: m.bot.V - (m.bot.V-m.top.V)*fr, Strong: m.bot.Strong || m.top.Strong}
		x := Coord{V: o.x + o.amp*math.Sin(tau*(float64(o.m)*t+o.ph2)), Strong: true}
		env := powCR(math.Sin(math.Pi*fr), 1.5)
		col := m.color.MulStrong(o.b * env * bright)
		stamp(L, x, y, col.V, o.size, Coord{}, 0.6, 0)
	}
}

// ---- flare -----------------------------------------------------------------

type flareLayer struct {
	p             Params
	color, streak Color
	anchors       [][2]float64
}

func (fl *flareLayer) Prepare(c *Context, p Params, _ *RNG) error {
	fl.p, fl.color, fl.streak = p, c.Color(p.S("color")), c.Color(p.S("streak_color"))
	work := append([]float64(nil), c.Seq.FlareMap()...)
	W, H := c.W, c.H
	fl.anchors = nil
	for j := 0; j < p.I("count"); j++ {
		best := 0
		for k, v := range work {
			if v > work[best] {
				best = k
			}
		}
		y, x := best/W, best%W
		fl.anchors = append(fl.anchors, [2]float64{float64(x), float64(y)})
		for yy := max(0, y-25); yy < min(H, y+25); yy++ {
			for xx := max(0, x-60); xx < min(W, x+60); xx++ {
				work[yy*W+xx] = 0
			}
		}
	}
	return nil
}

func (fl *flareLayer) envelope(c *Context, j int, t, fx, fy float64) float64 {
	half := fl.p.F("fade")
	var tc float64
	if sw := c.Sweep(fl.p.S("follow")); sw != nil {
		var ok bool
		if tc, ok = sw.Crossing(j%sw.Count, fx, fy); !ok {
			return 0
		}
	} else {
		tc = math.Mod(fl.p.F("phase")+float64(j)/float64(len(fl.anchors)), 1.0)
	}
	dt := math.Abs(t - tc)
	dt = math.Min(dt, 1.0-dt)
	if dt >= half {
		return 0
	}
	return 0.5 * (1.0 + math.Cos(math.Pi*dt/half))
}

func (fl *flareLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	length := fl.p.F("length")
	for j, a := range fl.anchors {
		b := fl.envelope(c, j, t, a[0], a[1])
		if b > 0.01 {
			fx, fy := Coord{V: a[0]}, Coord{V: a[1]}
			stamp(L, fx, fy, fl.color.MulWeak(fl.p.F("brightness")).MulStrong(b).V, 2.2,
				Coord{V: length * (0.7 + 0.3*b), Strong: true}, 0.8, 0.45)
			// anamorphic streak
			if s := fl.p.F("streak"); s > 0 {
				stamp(L, fx, fy, fl.streak.MulWeak(s).MulStrong(b).V, 1.0,
					Coord{V: length * 1.8}, 0.5, 0)
			}
		}
	}
}

// powCR is x**y as a correctly rounded C pow would give it, for the
// exponents the layers use; math.Pow can be an ulp off.
func powCR(x, y float64) float64 {
	switch {
	case x == 0 || x == 1:
		return x
	case y == 4:
		h := x * x
		l := math.FMA(x, x, -h) // x² = h + l exactly
		h2 := h * h
		l2 := math.FMA(h, h, -h2)
		return h2 + (l2 + 2*h*l)
	case y == 1.5 && x > 0:
		s := math.Sqrt(x)
		r := math.FMA(-s, s, x) // x = s² + r
		p := x * s
		e := math.FMA(x, s, -p)
		return p + (e + x*r/(2*s))
	}
	return math.Pow(x, y)
}
