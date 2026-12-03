package engine

import "math"

func init() {
	register(&LayerType{
		Type: "basic", Label: "基础调整", Group: "调色",
		Help:       "技术向基础调整：亮度、对比度、色相相位、高光、阴影、饱和度、伽马",
		NewRecolor: func() Recolor { return &basicLayer{} },
		Params: []ParamSpec{
			{Key: "brightness", Label: "亮度", Type: "float", Min: -1, Max: 1, Step: 0.01, Default: 0, Help: "直接加减整体亮度；0 不变"},
			{Key: "contrast", Label: "对比度", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 1, Help: "1 不变；大于 1 拉开明暗"},
			{Key: "phase", Label: "相位", Type: "float", Min: -180, Max: 180, Step: 1, Default: 0, Help: "旋转色相相位；0 不变"},
			{Key: "highlights", Label: "高光", Type: "float", Min: -1, Max: 1, Step: 0.01, Default: 0, Help: "负值压回高光，正值提亮高光"},
			{Key: "shadows", Label: "阴影", Type: "float", Min: -1, Max: 1, Step: 0.01, Default: 0, Help: "正值提亮暗部，负值压暗暗部"},
			{Key: "saturation", Label: "饱和度", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 1, Help: "1 不变；0 去色"},
			{Key: "gamma", Label: "伽马", Type: "float", Min: 0.2, Max: 3, Step: 0.01, Default: 1, Help: "大于 1 提亮中间调，小于 1 压暗中间调"},
		},
	})
}

type basicLayer struct{ p Params }

func (b *basicLayer) RecolorPrepare(_ *Context, p Params, _ *RNG) error {
	b.p = p
	return nil
}

func (b *basicLayer) Apply(_ *Context, s *Surface, _ float64) {
	p := b.p
	bright := p.F("brightness")
	contrast := p.F("contrast")
	highlights := p.F("highlights")
	shadows := p.F("shadows")
	sat := p.F("saturation")
	gamma := p.F("gamma")
	phase := p.F("phase") / 360
	if bright == 0 && contrast == 1 && highlights == 0 && shadows == 0 && sat == 1 && gamma == 1 && phase == 0 {
		return
	}
	for k, a := range s.A {
		if a <= 0.002 {
			continue
		}
		r := float64(s.R[k]) + bright
		g := float64(s.G[k]) + bright
		bb := float64(s.B[k]) + bright
		// contrast around middle grey
		r = (r-0.5)*contrast + 0.5
		g = (g-0.5)*contrast + 0.5
		bb = (bb-0.5)*contrast + 0.5
		// luminance-weighted highlight/shadow recovery
		l := lumaOf([3]float64{r, g, bb})
		adjust := highlights*0.38*l*l + shadows*0.38*(1-l)*(1-l)
		if l > 1e-4 {
			mul := (l + adjust) / l
			r, g, bb = r*mul, g*mul, bb*mul
		} else {
			r, g, bb = r+adjust, g+adjust, bb+adjust
		}
		// gamma, then saturation, then hue phase
		if gamma != 1 {
			inv := 1 / gamma
			r = math.Pow(clamp01(r), inv)
			g = math.Pow(clamp01(g), inv)
			bb = math.Pow(clamp01(bb), inv)
		}
		if phase != 0 || sat != 1 {
			h, hsvS, v := rgb2hsv(clamp01(r), clamp01(g), clamp01(bb))
			h = phase01(h + phase)
			hsvS = clamp01(hsvS * sat)
			r, g, bb = hsv2rgb(h, hsvS, v)
		}
		s.R[k] = float32(clamp01(r))
		s.G[k] = float32(clamp01(g))
		s.B[k] = float32(clamp01(bb))
	}
	for k := range s.Lum {
		s.Lum[k] = s.LuminanceAt(k)
	}
}
