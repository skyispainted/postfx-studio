package engine

import "math"

// Recolour effects change the artwork itself.  They are the equivalent of
// the hand-made colour sets, but live: hue/sat/value, a moving hue band, a
// breathing pulse, and two spatial effects (chromatic split, heat wave).

func init() {
	register(&LayerType{
		Type: "tint", Label: "调色", Group: "调色",
		Help:       "色相 / 饱和 / 明度 / 纵向渐变 / 明暗曲线 / 锐化，可替代手工调色",
		NewRecolor: func() Recolor { return &tintLayer{} },
		Params: []ParamSpec{
			{Key: "hue", Label: "色相", Type: "float", Min: -180, Max: 180, Step: 1, Default: 0, Help: "在色轮上转多少度，0 保持原色"},
			{Key: "sat", Label: "饱和×", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1},
			{Key: "val", Label: "明度×", Type: "float", Min: 0.2, Max: 3, Step: 0.01, Default: 1},
			{Key: "gradient", Label: "上亮下暗", Type: "float", Min: -0.8, Max: 0.8, Step: 0.01, Default: 0, Help: "从上到下把明度减去这个比例（负值=下亮上暗）"},
			{Key: "curve", Label: "对比曲线", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0, Help: "0 = 原样；0.35 约等于手工那套明暗曲线"},
			{Key: "sharpen", Label: "锐化", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0},
			{Key: "tint", Label: "染成", Type: "color", Default: "tint"},
			{Key: "mix", Label: "染色比例", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0},
		},
	})
	register(&LayerType{
		Type: "flow", Label: "颜色流动", Group: "调色",
		Help:       "一道色相变化从左往右流过整个字",
		NewRecolor: func() Recolor { return &flowLayer{} },
		Params: []ParamSpec{
			{Key: "amount", Label: "偏移角度", Type: "float", Min: 0, Max: 360, Step: 1, Default: 50},
			{Key: "width", Label: "流光宽度", Type: "float", Min: 5, Max: 300, Step: 1, Default: 80, Help: "一个完整色相周期的空间宽度（像素）"},
			{Key: "angle", Label: "方向", Type: "float", Min: -180, Max: 180, Step: 1, Default: 0},
			{Key: "speed", Label: "每圈流动周期", Type: "int", Min: 1, Max: 4, Step: 1, Default: 1},
		},
	})
	register(&LayerType{
		Type: "breathe", Label: "呼吸明暗", Group: "调色",
		Help:       "整体亮暗缓慢起伏（配合发光/描边的呼吸就有整体缩放的感觉）",
		NewRecolor: func() Recolor { return &breatheLayer{} },
		Params: []ParamSpec{
			{Key: "amount", Label: "起伏幅度", Type: "float", Min: 0, Max: 0.6, Step: 0.01, Default: 0.12},
			{Key: "phase", Label: "相位", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0},
		},
	})
	register(&LayerType{
		Type: "huecycle", Label: "呼吸变色", Group: "调色",
		Help:       "整段色调缓慢转动，回到起点仍无缝",
		NewRecolor: func() Recolor { return &hueCycleLayer{} },
		Params: []ParamSpec{
			{Key: "amount", Label: "色相摆幅", Type: "float", Min: 0, Max: 180, Step: 1, Default: 30},
			{Key: "sat", Label: "饱和×", Type: "float", Min: 0.5, Max: 2, Step: 0.01, Default: 1},
			{Key: "phase", Label: "相位", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0},
		},
	})
	register(&LayerType{
		Type: "chroma", Label: "色差", Group: "调色",
		Help:       "红蓝通道错位，故障 / 数码风；边缘更明显",
		NewRecolor: func() Recolor { return &chromaLayer{} },
		Params: []ParamSpec{
			{Key: "amount", Label: "错位", Type: "float", Min: -12, Max: 12, Step: 0.1, Default: 3},
			{Key: "angle", Label: "方向", Type: "float", Min: -180, Max: 180, Step: 1, Default: 0},
			{Key: "pulse", Label: "抖动", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.4, Help: "0 = 一直错位；>0 = 随循环忽大忽小"},
			{Key: "speed", Label: "抖动次数", Type: "int", Min: 1, Max: 8, Step: 1, Default: 2},
		},
	})
	register(&LayerType{
		Type: "heat", Label: "热浪扭曲", Group: "调色",
		Help:       "边缘出现轻微的热浪波动，适合火焰 / 幻术",
		NewRecolor: func() Recolor { return &heatLayer{} },
		Params: []ParamSpec{
			{Key: "amount", Label: "幅度", Type: "float", Min: 0, Max: 12, Step: 0.1, Default: 2.5},
			{Key: "freq", Label: "波纹密度", Type: "float", Min: 0.005, Max: 0.12, Step: 0.001, Default: 0.025, Help: "每像素几道波；越小波纹越宽越柔和"},
			{Key: "reach", Label: "作用宽度", Type: "float", Min: 1, Max: 40, Step: 0.5, Default: 6, Help: "从边缘往内多少像素受影响；主体中间保持清晰"},
			{Key: "speed", Label: "每圈波动次数", Type: "int", Min: 1, Max: 6, Step: 1, Default: 2},
		},
	})
}

// ---- tint / grading -----------------------------------------------------------

type tintLayer struct {
	p     Params
	color [3]float64
}

func (t *tintLayer) RecolorPrepare(c *Context, p Params, _ *RNG) error {
	t.p, t.color = p, c.Color(p.S("tint")).V
	return nil
}

func (t *tintLayer) Apply(c *Context, s *Surface, time float64) {
	hue, sat, val := t.p.F("hue"), t.p.F("sat"), t.p.F("val")
	grad, curve, mix := t.p.F("gradient"), t.p.F("curve"), t.p.F("mix")
	n := s.N()
	for k := 0; k < n; k++ {
		a := s.A[k]
		if a <= 1e-5 {
			continue
		}
		y := float64(k/c.W) / float64(max(1, c.H-1))
		v := val * (1 - grad*y)
		r, g, b := grade(float64(s.R[k]), float64(s.G[k]), float64(s.B[k]), hue, sat, v, t.color, mix)
		if curve > 0 {
			r, g, b = smoothCurve(r, curve), smoothCurve(g, curve), smoothCurve(b, curve)
		}
		s.R[k], s.G[k], s.B[k] = float32(clamp01(r)), float32(clamp01(g)), float32(clamp01(b))
		s.Lum[k] = s.LuminanceAt(k)
	}
	if sk := t.p.F("sharpen"); sk > 0 {
		r := Gauss32(s.R, c.H, c.W, 1.0)
		g := Gauss32(s.G, c.H, c.W, 1.0)
		b := Gauss32(s.B, c.H, c.W, 1.0)
		amt := float32(sk * 0.45)
		for k := 0; k < n; k++ {
			s.R[k] = float32(clamp01(float64(s.R[k] + (s.R[k]-r[k])*amt)))
			s.G[k] = float32(clamp01(float64(s.G[k] + (s.G[k]-g[k])*amt)))
			s.B[k] = float32(clamp01(float64(s.B[k] + (s.B[k]-b[k])*amt)))
			s.Lum[k] = s.LuminanceAt(k)
		}
	}
}

// ---- hue flow -----------------------------------------------------------------

type flowLayer struct {
	p      Params
	ca, sa float64
	speed  int
}

func (f *flowLayer) RecolorPrepare(c *Context, p Params, _ *RNG) error {
	f.p = p
	f.ca = math.Cos(p.F("angle") * math.Pi / 180)
	f.sa = math.Sin(p.F("angle") * math.Pi / 180)
	f.speed = p.I("speed")
	return nil
}

func (f *flowLayer) Apply(c *Context, s *Surface, t float64) {
	amount, width := f.p.F("amount"), max(1, f.p.F("width"))
	shift := t * float64(f.speed) * width
	n := s.N()
	for k := 0; k < n; k++ {
		if s.A[k] <= 1e-5 {
			continue
		}
		x, y := float64(k%c.W), float64(k/c.W)
		u := x*f.ca + y*f.sa - shift
		h := amount * math.Sin(tau*u/width)
		r, g, b := grade(float64(s.R[k]), float64(s.G[k]), float64(s.B[k]), h, 1, 1, [3]float64{}, 0)
		s.R[k], s.G[k], s.B[k] = float32(r), float32(g), float32(b)
		s.Lum[k] = s.LuminanceAt(k)
	}
}

// ---- breathing brightness -----------------------------------------------------

type breatheLayer struct {
	p Params
}

func (b *breatheLayer) RecolorPrepare(_ *Context, p Params, _ *RNG) error { b.p = p; return nil }

func (b *breatheLayer) Apply(c *Context, s *Surface, t float64) {
	m := 1 + b.p.F("amount")*math.Sin(tau*(t+b.p.F("phase")))
	for k := range s.R {
		if s.A[k] <= 1e-5 {
			continue
		}
		s.R[k] = float32(clamp01(float64(s.R[k]) * m))
		s.G[k] = float32(clamp01(float64(s.G[k]) * m))
		s.B[k] = float32(clamp01(float64(s.B[k]) * m))
		s.Lum[k] = s.LuminanceAt(k)
	}
}

// ---- breathing hue ------------------------------------------------------------

type hueCycleLayer struct {
	p Params
}

func (h *hueCycleLayer) RecolorPrepare(_ *Context, p Params, _ *RNG) error { h.p = p; return nil }

func (h *hueCycleLayer) Apply(c *Context, s *Surface, t float64) {
	hue := h.p.F("amount") * math.Sin(tau*(t+h.p.F("phase")))
	sat := h.p.F("sat")
	for k := range s.R {
		if s.A[k] <= 1e-5 {
			continue
		}
		r, g, b := grade(float64(s.R[k]), float64(s.G[k]), float64(s.B[k]), hue, sat, 1, [3]float64{}, 0)
		s.R[k], s.G[k], s.B[k] = float32(r), float32(g), float32(b)
		s.Lum[k] = s.LuminanceAt(k)
	}
}

// ---- chromatic aberration -----------------------------------------------------

type chromaLayer struct {
	p      Params
	ca, sa float64
}

func (c *chromaLayer) RecolorPrepare(_ *Context, p Params, _ *RNG) error {
	c.p = p
	c.ca, c.sa = math.Cos(p.F("angle")*math.Pi/180), math.Sin(p.F("angle")*math.Pi/180)
	return nil
}

func (c *chromaLayer) Apply(ctx *Context, s *Surface, t float64) {
	amt := c.p.F("amount")
	if p := c.p.F("pulse"); p > 0 {
		amt *= 1 + p*math.Sin(tau*(float64(c.p.I("speed"))*t))
	}
	W, H := ctx.W, ctx.H
	zero := make([]float32, W*H)
	r, g, b, a := s.R, s.G, s.B, s.A
	or := make([]float32, len(r))
	og := make([]float32, len(r))
	ob := make([]float32, len(r))
	oa := make([]float32, len(r))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			k := y*W + x
			rr, _, _, ra := bilinear(r, zero, zero, a, W, H, float64(x)+amt*c.ca, float64(y)+amt*c.sa)
			_, gg, _, _ := bilinear(zero, g, zero, a, W, H, float64(x), float64(y))
			_, _, bb, ba := bilinear(zero, zero, b, a, W, H, float64(x)-amt*c.ca, float64(y)-amt*c.sa)
			or[k], og[k], ob[k], oa[k] = float32(rr), float32(gg), float32(bb), float32(max(ra, ba))
		}
	}
	copy(s.R, or)
	copy(s.G, og)
	copy(s.B, ob)
	for k := range oa {
		oa[k] = max(oa[k], s.A[k])
	}
	copy(s.A, oa)
	for k := range s.Lum {
		s.Lum[k] = s.LuminanceAt(k)
	}
}

// ---- heat wave ----------------------------------------------------------------

type heatLayer struct {
	p Params
}

func (h *heatLayer) RecolorPrepare(ctx *Context, p Params, _ *RNG) error {
	h.p = p
	return nil
}

// weight follows the live frame's edge (see FrameEdgeDist).
func (h *heatLayer) weight(ctx *Context, t float64) []float32 {
	reach := max(1, h.p.F("reach"))
	i, a := ctx.FrameAlphaAt(t)
	dist := ctx.FrameEdgeDist(i, a)
	w := make([]float32, len(dist))
	for k, d := range dist {
		if d >= 0 {
			w[k] = 1
			continue
		}
		x := -float64(d) / reach
		w[k] = float32(math.Exp(-x * x))
	}
	return w
}

func (h *heatLayer) Apply(ctx *Context, s *Surface, t float64) {
	amt, freq := h.p.F("amount"), h.p.F("freq")
	if amt == 0 {
		return
	}
	W, H := ctx.W, ctx.H
	n := W * H
	pr := make([]float32, n)
	pg := make([]float32, n)
	pb := make([]float32, n)
	for k := 0; k < n; k++ {
		a := s.A[k]
		pr[k], pg[k], pb[k] = s.R[k]*a, s.G[k]*a, s.B[k]*a
	}
	nr := make([]float32, n)
	ng := make([]float32, n)
	nb := make([]float32, n)
	na := make([]float32, n)
	ph := float64(h.p.I("speed")) * t * tau
	w := freq * tau
	weight := h.weight(ctx, t)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			k := y*W + x
			fx, fy := float64(x), float64(y)
			// Two broad, crossed waves avoid the row-by-row saw-tooth look.
			wobble := math.Sin(fy*w+ph+0.8*math.Sin(fx*w*0.45-ph)) +
				0.35*math.Sin(fy*w*1.9-ph+fx*w*0.25)
			dx := amt * float64(weight[k]) * wobble / 1.35
			dy := amt * 0.22 * float64(weight[k]) * math.Sin(fx*w*0.7-ph+fy*w*0.2)
			rr, gg, bb, aa := bilinear(pr, pg, pb, s.A, W, H, fx+dx, fy+dy)
			// Layers may add coverage but never erase the artwork.  Where the
			// wave pulls coverage away, keep the original colour underneath.
			a0 := float64(s.A[k])
			A := max(aa, a0)
			fill := A - aa
			rr += fill * float64(s.R[k])
			gg += fill * float64(s.G[k])
			bb += fill * float64(s.B[k])
			na[k] = float32(A)
			if A > 1e-6 {
				nr[k], ng[k], nb[k] = float32(rr/A), float32(gg/A), float32(bb/A)
			}
		}
	}
	copy(s.R, nr)
	copy(s.G, ng)
	copy(s.B, nb)
	copy(s.A, na)
	for k := range s.Lum {
		s.Lum[k] = s.LuminanceAt(k)
	}
}
