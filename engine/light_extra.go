package engine

import "math"

func init() {
	register(&LayerType{
		Type: "outline", Label: "发光描边", Group: "新光效",
		Help: "贴着字外圈的彩色描边，常亮或呼吸；浅色底也清楚",
		Params: []ParamSpec{
			{Key: "width", Label: "宽度", Type: "int", Min: 1, Max: 8, Step: 1, Default: 1},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 0.8},
			{Key: "softness", Label: "柔化", Type: "float", Min: 0.2, Max: 1, Step: 0.01, Default: 0.55},
			{Key: "pulse", Label: "呼吸", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.15},
			{Key: "color", Label: "颜色", Type: "color", Default: "hi"},
		},
		New: func() Layer { return &strokeLayer{} },
	})
	register(&LayerType{
		Type: "chase", Label: "轮廓流光", Group: "新光效",
		Help: "一段亮光沿着字的轮廓跑一圈",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 0.9},
			{Key: "span", Label: "亮段长度", Type: "float", Min: 0.05, Max: 1, Step: 0.01, Default: 0.28, Help: "占整圈轮廓的比例"},
			{Key: "count", Label: "每圈几段", Type: "int", Min: 1, Max: 4, Step: 1, Default: 1},
			{Key: "step", Label: "光点间距", Type: "float", Min: 2, Max: 20, Step: 0.5, Default: 5},
			{Key: "size", Label: "光点大小", Type: "float", Min: 0.3, Max: 6, Step: 0.1, Default: 1.1},
			{Key: "color", Label: "颜色", Type: "color", Default: "hi"},
		},
		New: func() Layer { return &chaseLayer{} },
	})
	register(&LayerType{
		Type: "ring", Label: "光圈 / 冲击波", Group: "新光效",
		Help: "每圈从中心扩散一个圆环，扩散完淡出",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 0.7},
			{Key: "radius", Label: "最大半径", Type: "float", Min: 10, Max: 600, Step: 1, Default: 96},
			{Key: "width", Label: "环宽", Type: "float", Min: 1, Max: 60, Step: 0.5, Default: 10},
			{Key: "count", Label: "每圈几次", Type: "int", Min: 1, Max: 3, Step: 1, Default: 1},
			{Key: "aspect", Label: "横向拉长", Type: "float", Min: 0.5, Max: 2, Step: 0.01, Default: 1.5},
			{Key: "color", Label: "颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &ringLayer{} },
	})
	register(&LayerType{
		Type: "orbit", Label: "环绕光尘", Group: "新光效",
		Help: "光点沿椭圆绕字转，转到后面时变暗",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 0, Max: 120, Step: 1, Default: 40},
			{Key: "rx", Label: "横向半径", Type: "float", Min: 10, Max: 600, Step: 1, Default: 135},
			{Key: "ry", Label: "纵向半径", Type: "float", Min: 5, Max: 400, Step: 1, Default: 45},
			{Key: "thickness", Label: "轨道厚度", Type: "float", Min: 0, Max: 60, Step: 0.5, Default: 10},
			{Key: "speed", Label: "速度(圈/循环)", Type: "float", Min: -2, Max: 2, Step: 0.01, Default: 1},
			{Key: "size", Label: "大小", Type: "float", Min: 0.3, Max: 4, Step: 0.05, Default: 1.1},
			{Key: "strength", Label: "亮度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.0},
			{Key: "color", Label: "颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &orbitLayer{} },
	})
	register(&LayerType{
		Type: "rays", Label: "背后神光", Group: "新光效",
		Help: "字背后旋转的放射状光束",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.4},
			{Key: "rays", Label: "光束数", Type: "int", Min: 3, Max: 40, Step: 1, Default: 12},
			{Key: "sharpness", Label: "锐度", Type: "float", Min: 0.5, Max: 8, Step: 0.1, Default: 2.5},
			{Key: "inner", Label: "内圈淡出", Type: "float", Min: 0, Max: 0.9, Step: 0.01, Default: 0.2},
			{Key: "spin", Label: "每圈转数", Type: "int", Min: 0, Max: 2, Step: 1, Default: 1},
			{Key: "color", Label: "颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &raysLayer{} },
	})
	register(&LayerType{
		Type: "embers", Label: "火星余烬", Group: "粒子",
		Help: "火星往外迸出后受重力下落、闪烁",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 0, Max: 150, Step: 1, Default: 24},
			{Key: "strength", Label: "亮度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1},
			{Key: "rise", Label: "上升高度", Type: "float", Min: 1, Max: 80, Step: 1, Default: 18},
			{Key: "spread", Label: "左右散开", Type: "float", Min: 1, Max: 80, Step: 1, Default: 22},
			{Key: "speed", Label: "速度(次/圈)", Type: "int", Min: 1, Max: 4, Step: 1, Default: 2},
			{Key: "color", Label: "颜色", Type: "color", Default: "#ff8a3c"},
		},
		New: func() Layer { return &embersLayer{} },
	})
	register(&LayerType{
		Type: "lightning", Label: "电弧闪电", Group: "特殊",
		Help: "轮廓上随机出现锯齿电弧，一闪即灭",
		Params: []ParamSpec{
			{Key: "count", Label: "每圈次数", Type: "int", Min: 1, Max: 8, Step: 1, Default: 3},
			{Key: "segments", Label: "锯齿段数", Type: "int", Min: 2, Max: 16, Step: 1, Default: 7},
			{Key: "jitter", Label: "抖动", Type: "float", Min: 1, Max: 30, Step: 0.5, Default: 9},
			{Key: "length", Label: "长度", Type: "float", Min: 10, Max: 200, Step: 1, Default: 48},
			{Key: "fade", Label: "持续时间", Type: "float", Min: 0.01, Max: 0.4, Step: 0.005, Default: 0.08},
			{Key: "strength", Label: "亮度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 1.1},
			{Key: "color", Label: "颜色", Type: "color", Default: "#bfa8ff"},
		},
		New: func() Layer { return &lightningLayer{} },
	})
	register(&LayerType{
		Type: "snow", Label: "飘落粒子", Group: "粒子",
		Help: "星屑 / 雪花 / 花瓣从上往下飘",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 0, Max: 200, Step: 1, Default: 30},
			{Key: "strength", Label: "亮度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.8},
			{Key: "size", Label: "大小", Type: "float", Min: 0.3, Max: 4, Step: 0.05, Default: 0.9},
			{Key: "grain", Label: "细长", Type: "float", Min: 0.3, Max: 5, Step: 0.05, Default: 1.6, Help: "越大越像花瓣/雪片而不是圆点"},
			{Key: "sway", Label: "左右摆动", Type: "float", Min: 1, Max: 40, Step: 1, Default: 10},
			{Key: "speed", Label: "速度(次/圈)", Type: "int", Min: 1, Max: 4, Step: 1, Default: 1},
			{Key: "spin", Label: "自旋", Type: "float", Min: 0, Max: 2, Step: 0.05, Default: 0.3},
			{Key: "color", Label: "颜色", Type: "color", Default: "#e8f2ff"},
		},
		New: func() Layer { return &snowLayer{} },
	})
	register(&LayerType{
		Type: "ghosts", Label: "镜头光斑", Group: "特殊",
		Help: "沿光源到画面中心的方向排一串彩色光圈虚影",
		Params: []ParamSpec{
			{Key: "count", Label: "数量", Type: "int", Min: 1, Max: 10, Step: 1, Default: 5},
			{Key: "spacing", Label: "间距", Type: "float", Min: 0.02, Max: 1, Step: 0.01, Default: 0.35},
			{Key: "size", Label: "大小", Type: "float", Min: 1, Max: 80, Step: 0.5, Default: 12},
			{Key: "brightness", Label: "亮度", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 0.35},
			{Key: "follow", Label: "跟随扫光", Type: "layer", Of: "sweep", Default: "sweep", Help: "空 = 一直有"},
			{Key: "color", Label: "颜色", Type: "color", Default: "tint"},
		},
		New: func() Layer { return &ghostsLayer{} },
	})
	register(&LayerType{
		Type: "flash", Label: "整体闪白", Group: "特殊",
		Help: "每圈整体亮一下再恢复，节奏感强",
		Params: []ParamSpec{
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 0.6},
			{Key: "phase", Label: "出现时机", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.5},
			{Key: "width", Label: "持续时间", Type: "float", Min: 0.01, Max: 0.5, Step: 0.005, Default: 0.12},
			{Key: "sharp", Label: "锐度", Type: "float", Min: 1, Max: 8, Step: 0.1, Default: 3},
			{Key: "color", Label: "颜色", Type: "color", Default: "hi"},
		},
		New: func() Layer { return &flashLayer{} },
	})
}

// ---- helpers ----------------------------------------------------------------

// boxMin = scipy minimum_filter (separable), used for outlines.
func boxMin(src []float32, W, H, r int) []float32 {
	if r < 1 {
		return src
	}
	tmp := make([]float32, len(src))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			v := src[y*W+x]
			for xx := max(0, x-r); xx <= min(W-1, x+r); xx++ {
				v = min(v, src[y*W+xx])
			}
			tmp[y*W+x] = v
		}
	}
	out := make([]float32, len(src))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			v := tmp[y*W+x]
			for yy := max(0, y-r); yy <= min(H-1, y+r); yy++ {
				v = min(v, tmp[yy*W+x])
			}
			out[y*W+x] = v
		}
	}
	return out
}

func invert32(a []float32) []float32 {
	out := make([]float32, len(a))
	for i, v := range a {
		out[i] = 1 - v
	}
	return out
}

// edgeDistance approximates distance to the silhouette edge in px (positive
// inside, negative outside) from the stable alpha, for outline effects.
func edgeDistance(stable []float32, W, H, width int) []float32 {
	er := boxMin(stable, W, H, width)
	di := invert32(boxMin(invert32(stable), W, H, width))
	n := len(stable)
	out := make([]float32, n)
	for k := 0; k < n; k++ {
		out[k] = float32(float64(di[k]-er[k]) * float64(width) * 0.5)
	}
	// normalise to [-width, width] using the alpha ramp itself
	for k := 0; k < n; k++ {
		out[k] = (stable[k]-er[k])/max(1e-4, di[k]-er[k])*float32(width*2) - float32(width)
	}
	return out
}

func centerOf(c *Context) (float64, float64) {
	return (float64(c.BX0) + float64(c.BX1)) / 2, (float64(c.BY0) + float64(c.BY1)) / 2
}

// ---- outline stroke -----------------------------------------------------------

type strokeLayer struct {
	p     Params
	color Color
	dist  []float32
	mask  []float32
}

func (s *strokeLayer) Prepare(c *Context, p Params, _ *RNG) error {
	s.p, s.color = p, c.Color(p.S("color"))
	s.dist = edgeDistance(c.Stable, c.W, c.H, p.I("width"))
	s.mask = c.Stable
	return nil
}

func (s *strokeLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	soft, width, base := s.p.F("softness"), float64(s.p.I("width")), s.p.F("strength")
	pulse := 1 + s.p.F("pulse")*math.Sin(tau*t)
	for k, d := range s.dist {
		a := float64(s.mask[k])
		if a < 0.01 {
			continue
		}
		// band around the edge; fades smoothly to both sides
		x := math.Abs(float64(d)) / (width * soft)
		band := math.Exp(-x * x)
		e := band * (0.2 + 0.8*math.Sqrt(a)) * base * pulse
		if e < 1e-4 {
			continue
		}
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*s.color.V[ch])
		}
	}
}

// ---- outline chase ------------------------------------------------------------

type boundaryPoint struct{ x, y, s float64 }
type chaseLayer struct {
	p     Params
	color Color
	pts   []boundaryPoint
	total float64
}

func (s *chaseLayer) Prepare(c *Context, p Params, _ *RNG) error {
	s.p, s.color = p, c.Color(p.S("color"))
	// a solid outline: one step inside the silhouette, walked in raster order
	var pts [][2]float64
	for y := 1; y < c.H-1; y++ {
		for x := 1; x < c.W-1; x++ {
			k := y*c.W + x
			if c.Stable[k] < 0.5 {
				continue
			}
			if c.Stable[k-c.W] < 0.05 || c.Stable[k+c.W] < 0.05 ||
				c.Stable[k-1] < 0.05 || c.Stable[k+1] < 0.05 {
				pts = append(pts, [2]float64{float64(x), float64(y)})
			}
		}
	}
	if len(pts) == 0 {
		return nil
	}
	// order roughly along the outline: nearest-neighbour walk from the first
	used := make([]bool, len(pts))
	cur := 0
	used[0] = true
	order := []int{0}
	for len(order) < len(pts) {
		best, bd := -1, math.Inf(1)
		for j, q := range pts {
			if used[j] {
				continue
			}
			dx, dy := q[0]-pts[cur][0], q[1]-pts[cur][1]
			if d := dx*dx + dy*dy; d < bd {
				best, bd = j, d
			}
			if bd < 2.5 {
				break
			}
		}
		if best < 0 {
			break
		}
		used[best] = true
		order = append(order, best)
		cur = best
	}
	s.pts = nil
	acc := 0.0
	for n, j := range order {
		if n > 0 {
			dx, dy := pts[j][0]-pts[order[n-1]][0], pts[j][1]-pts[order[n-1]][1]
			acc += math.Hypot(dx, dy)
		}
		s.pts = append(s.pts, boundaryPoint{pts[j][0], pts[j][1], acc})
	}
	s.total = acc
	return nil
}

func (s *chaseLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	if s.total <= 0 {
		return
	}
	n := s.p.I("count")
	step := s.p.F("step")
	span := s.p.F("span")
	for j, q := range s.pts {
		// one dot per ~step px of outline; cheap and looks continuous
		if j > 0 {
			prev := s.pts[j-1]
			if math.Hypot(q.x-prev.x, q.y-prev.y) < step*0.5 {
				continue
			}
		}
		u := q.s / s.total
		b := 0.0
		for k := 0; k < n; k++ {
			ph := math.Mod(t+float64(k)/float64(n)-u, 1.0)
			if ph < span {
				v := math.Sin(math.Pi * ph / span)
				b = math.Max(b, v)
			}
		}
		if b < 0.01 {
			continue
		}
		stampOriented(L, q.x, q.y, 0, s.p.F("size")*1.4, s.p.F("size")*0.9,
			s.color.V, s.p.F("strength")*b*0.7)
	}
}

// ---- expanding ring -----------------------------------------------------------

type ringLayer struct {
	p     Params
	color Color
	cx    float64
	cy    float64
}

func (r *ringLayer) Prepare(c *Context, p Params, _ *RNG) error {
	r.p, r.color = p, c.Color(p.S("color"))
	r.cx, r.cy = centerOf(c)
	return nil
}

func (r *ringLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	n, rad, width, aspect := r.p.I("count"), r.p.F("radius"), r.p.F("width"), r.p.F("aspect")
	str := r.p.F("strength")
	for k := 0; k < n; k++ {
		ph := math.Mod(t*float64(n)+float64(k)/float64(n), 1.0)
		rr := rad * ph
		// fade to zero at the ring's maximum radius so the canvas border
		// never clips it into a rectangle
		fade := 1.0
		if ph > 0.72 {
			fade = math.Cos(math.Pi / 2 * (ph - 0.72) / 0.28)
		}
		env := math.Pow(math.Sin(math.Pi*ph), 1.2) * str * fade
		if env < 1e-3 {
			continue
		}
		inner, outer := rr-width, rr+width
		for y := max(0, int(r.cy-outer/aspect)-1); y <= min(c.H-1, int(r.cy+outer/aspect)+1); y++ {
			for x := max(0, int(r.cx-outer)-1); x <= min(c.W-1, int(r.cx+outer)+1); x++ {
				dx := (float64(x) - r.cx) / aspect
				dy := float64(y) - r.cy
				dd := math.Hypot(dx, dy)
				if dd < inner || dd > outer {
					continue
				}
				xq := (dd - rr) / width
				e := math.Exp(-xq*xq) * env
				// soft radial envelope: continuous everywhere, so there is
				// never a visible disc/sheet where the ring ends
				e *= math.Exp(-math.Pow(dd/rad, 4))
				e *= 1 - 0.55*float64(c.Stable[y*c.W+x])
				kk := y*c.W + x
				for ch := 0; ch < 3; ch++ {
					L.add(kk, ch, e*r.color.V[ch])
				}
			}
		}
	}
}

// ---- orbiting motes -----------------------------------------------------------

type orbitParticle struct {
	ph, off, sz, spd, depth, phase float64
}

type orbitLayer struct {
	p     Params
	color Color
	cx    float64
	cy    float64
	ps    []orbitParticle
}

func (o *orbitLayer) Prepare(c *Context, p Params, rng *RNG) error {
	o.p, o.color = p, c.Color(p.S("color"))
	o.cx, o.cy = centerOf(c)
	o.ps = nil
	for j := 0; j < p.I("count"); j++ {
		o.ps = append(o.ps, orbitParticle{
			ph: rng.Random(), off: rng.Uniform(-1, 1), sz: rng.Uniform(0.6, 1.4),
			spd: rng.Uniform(0.85, 1.15), depth: rng.Random(), phase: rng.Random(),
		})
	}
	return nil
}

func (o *orbitLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	rx, ry := o.p.F("rx"), o.p.F("ry")
	th, speed, size := o.p.F("thickness"), o.p.F("speed"), o.p.F("size")
	str := o.p.F("strength")
	for _, q := range o.ps {
		a := tau * (q.ph + t*q.spd*speed)
		dx := o.cx + rx*math.Cos(a)
		dy := o.cy + ry*math.Sin(a)
		// particles at the top of the ellipse are behind the title
		behind := clamp01(-math.Sin(a))
		dx += q.off * th * math.Cos(a+math.Pi/2) * 0.3
		dy += q.off * th * math.Sin(a+math.Pi/2) * 0.3
		b := (0.35 + 0.65*q.depth) * (1 - 0.6*behind)
		b *= 0.7 + 0.3*math.Sin(tau*(3*t+q.phase))
		stampOriented(L, dx, dy, a, size*q.sz*1.4, size*q.sz*0.8, o.color.V, str*b*0.8)
	}
}

// ---- god rays -----------------------------------------------------------------

type raysLayer struct {
	p     Params
	color Color
	// per-pixel angular phase and radial envelope, precomputed; at render
	// time a 256-entry lookup table rotates, so no trig per frame
	phase, env []float32
	lut        []float32
}

const rayLUT = 256

func (r *raysLayer) Prepare(c *Context, p Params, _ *RNG) error {
	r.p, r.color = p, c.Color(p.S("color"))
	cx, cy := centerOf(c)
	n := p.I("rays")
	sharp, inner := p.F("sharpness"), p.F("inner")
	maxR := 0.5
	ang := make([]float64, c.W*c.H)
	rad := make([]float64, c.W*c.H)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			k := y*c.W + x
			ang[k] = math.Atan2(dy, dx)
			rad[k] = math.Hypot(dx, dy)
			maxR = math.Max(maxR, rad[k])
		}
	}
	r.phase = make([]float32, len(ang))
	r.env = make([]float32, len(ang))
	for k := range ang {
		rr := rad[k] / maxR
		r.phase[k] = float32(float64(n) * ang[k] / tau)
		r.env[k] = float32(rr * math.Min(1, rr/0.25*(1-inner)+inner) * (1 - 0.5*float64(c.Stable[k])))
	}
	r.lut = make([]float32, rayLUT)
	for i := range r.lut {
		v := math.Sin(tau * float64(i) / rayLUT)
		r.lut[i] = float32(math.Pow(max(0, v), sharp))
	}
	return nil
}

func (r *raysLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	spin := float64(r.p.I("spin"))
	str := r.p.F("strength")
	shift := spin * t * rayLUT
	for k, ph := range r.phase {
		u := math.Mod(float64(ph)*rayLUT+shift+rayLUT*1024, rayLUT)
		i0 := int(u)
		fr := float32(u - float64(i0))
		v := r.lut[i0]*(1-fr) + r.lut[(i0+1)%rayLUT]*fr
		e := float64(v * r.env[k] * float32(str))
		if e < 1e-4 {
			continue
		}
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*r.color.V[ch])
		}
	}
}

// ---- embers -------------------------------------------------------------------

type emberParticle struct {
	x, ph, rise, sway, sz, spd, flick float64
}

type embersLayer struct {
	p     Params
	color Color
	ps    []emberParticle
	top   float64
	bot   float64
}

func (e *embersLayer) Prepare(c *Context, p Params, rng *RNG) error {
	e.p, e.color = p, c.Color(p.S("color"))
	e.ps = nil
	for j := 0; j < p.I("count"); j++ {
		e.ps = append(e.ps, emberParticle{
			x: rng.Uniform(float64(c.BX0), float64(c.BX1)), ph: rng.Random(),
			rise: rng.Uniform(0.4, 1.2), sway: rng.Uniform(0.3, 1),
			sz: rng.Uniform(0.5, 1.3), spd: float64(rng.Integers(1, 3)), flick: rng.Random(),
		})
	}
	e.bot = float64(c.BY1) + 6
	e.top = float64(c.BY0) - p.F("rise")
	return nil
}

func (e *embersLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	spread, str := e.p.F("spread"), e.p.F("strength")
	for _, q := range e.ps {
		ph := math.Mod(t*float64(e.p.I("speed"))*q.spd+q.ph, 1.0)
		x := q.x + spread*math.Sin(math.Pi*ph)*q.sway
		y := e.bot - (e.bot-e.top)*ph
		env := math.Sin(math.Pi * ph)
		tw := 0.55 + 0.45*math.Sin(tau*(7*t+q.flick))
		c := [3]float64{e.color.V[0], e.color.V[1] * (0.55 + 0.45*q.sway), e.color.V[2]}
		stampOriented(L, x, y, math.Pi/2+math.Sin(ph*9)*0.5, q.sz*2.2, q.sz*0.8, c, str*env*tw*q.rise)
	}
}

// ---- lightning ----------------------------------------------------------------

type bolt struct {
	pts      [][2]float64
	tc, half float64
}

type lightningLayer struct {
	p     Params
	color Color
	bolts []bolt
}

func (l *lightningLayer) Prepare(c *Context, p Params, rng *RNG) error {
	l.p, l.color = p, c.Color(p.S("color"))
	n := p.I("count")
	l.bolts = nil
	for j := 0; j < n; j++ {
		a := rng.Uniform(0, tau)
		cx, cy := centerOf(c)
		// start on the silhouette boundary in direction a
		x0, y0 := cx, cy
		for r := 0; r < max(c.W, c.H); r += 2 {
			x, y := int(cx+float64(r)*math.Cos(a)), int(cy+float64(r)*math.Sin(a))
			if x < 0 || y < 0 || x >= c.W || y >= c.H {
				break
			}
			if c.Stable[y*c.W+x] > 0.3 {
				x0, y0 = float64(x), float64(y)
			}
			if c.Stable[y*c.W+x] > 0.3 && r > 4 {
				break
			}
		}
		seg := p.I("segments")
		length := p.F("length")
		jit := p.F("jitter")
		dir := a + rng.Uniform(-0.8, 0.8)
		pts := make([][2]float64, seg+1)
		for s := 0; s <= seg; s++ {
			u := float64(s) / float64(seg)
			pts[s] = [2]float64{x0 + math.Cos(dir)*length*u + rng.Uniform(-jit, jit)*u,
				y0 + math.Sin(dir)*length*u + rng.Uniform(-jit, jit)*u}
		}
		l.bolts = append(l.bolts, bolt{pts: pts, tc: float64(j) / float64(n), half: p.F("fade")})
	}
	return nil
}

func (l *lightningLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	for _, b := range l.bolts {
		dt := math.Abs(t - b.tc)
		dt = math.Min(dt, 1-dt)
		if dt >= b.half {
			continue
		}
		env := math.Pow(1-dt/b.half, 2.2)
		for s := 1; s < len(b.pts); s++ {
			p0, p1 := b.pts[s-1], b.pts[s]
			d := math.Hypot(p1[0]-p0[0], p1[1]-p0[1])
			steps := max(1, int(d))
			for q := 0; q < steps; q++ {
				u := float64(q) / float64(steps)
				x, y := p0[0]+(p1[0]-p0[0])*u, p0[1]+(p1[1]-p0[1])*u
				stampOriented(L, x, y, 0, 1.4, 1.2, l.color.V, l.p.F("strength")*env*(0.7+0.3*u))
			}
		}
	}
}

// ---- falling particles --------------------------------------------------------

type snowParticle struct {
	x, ph, sway, sz, spd, spin, grain float64
}

type snowLayer struct {
	p     Params
	color Color
	ps    []snowParticle
}

func (s *snowLayer) Prepare(c *Context, p Params, rng *RNG) error {
	s.p, s.color = p, c.Color(p.S("color"))
	s.ps = nil
	for j := 0; j < p.I("count"); j++ {
		s.ps = append(s.ps, snowParticle{
			x: rng.Uniform(0, float64(c.W)), ph: rng.Random(), sway: rng.Uniform(0.4, 1.2),
			sz: rng.Uniform(0.6, 1.4), spd: float64(rng.Integers(1, 3)), spin: float64(rng.Integers(1, 4)), grain: rng.Uniform(0.6, 1.4),
		})
	}
	return nil
}

func (s *snowLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	sway, size, grain, str := s.p.F("sway"), s.p.F("size"), s.p.F("grain"), s.p.F("strength")
	for _, q := range s.ps {
		ph := math.Mod(t*float64(s.p.I("speed"))*q.spd+q.ph, 1.0)
		if ph < 0 {
			ph++
		}
		x := q.x + sway*math.Sin(tau*(ph+q.ph))*q.sway
		x = math.Mod(x, float64(c.W))
		if x < 0 {
			x += float64(c.W)
		}
		// travel from above the canvas to below it, fading in and out at the
		// ends so nothing pops at the loop seam
		y := -12 + ph*(float64(c.H)+24)
		// integer turns per loop keep the seam: same angle at t=0 and t=1
		turns := max(1, int(math.Round(s.p.F("spin")*q.spin*float64(s.p.I("speed")))))
		ang := tau * math.Mod(t*float64(turns), 1.0)
		env := math.Pow(math.Sin(math.Pi*ph), 0.6)
		stampOriented(L, x, y, ang, size*q.sz*grain*q.grain, size*q.sz*0.55,
			s.color.V, str*env*0.9)
	}
}

// ---- lens ghosts --------------------------------------------------------------

type ghostsLayer struct {
	p      Params
	color  Color
	src    [2]float64
	cx, cy float64
}

func (g *ghostsLayer) Prepare(c *Context, p Params, _ *RNG) error {
	g.p, g.color = p, c.Color(p.S("color"))
	g.src = [2]float64{}
	if sw := c.Sweep(p.S("follow")); sw != nil {
		// brightest stable point is the usual light source
		g.src[0], g.src[1] = brightestStable(c)
	} else {
		g.src[0], g.src[1] = brightestStable(c)
	}
	g.cx, g.cy = centerOf(c)
	return nil
}

func (g *ghostsLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	n := g.p.I("count")
	sp, size, br := g.p.F("spacing"), g.p.F("size"), g.p.F("brightness")
	// if following a sweep, fade in around its pass over the source
	env := 1.0
	if sw := c.Sweep(g.p.S("follow")); sw != nil {
		if tc, ok := sw.Crossing(0, g.src[0], g.src[1]); ok {
			dt := math.Abs(t - tc)
			dt = math.Min(dt, 1-dt)
			half := 0.10
			if dt >= half {
				return
			}
			env = math.Pow(1-dt/half, 1.5)
		}
	}
	dx, dy := g.src[0]-g.cx, g.src[1]-g.cy
	for j := 0; j < n; j++ {
		u := sp * float64(j+1)
		x, y := g.src[0]-2*dx*u, g.src[1]-2*dy*u
		r := size * (1 + 0.35*float64(j%3))
		c := [3]float64{g.color.V[0], g.color.V[1], g.color.V[2]}
		if j%2 == 1 {
			c = [3]float64{c[2], c[0], c[1]}
		}
		stampOriented(L, x, y, 0, r, r, c, br*env*(1-0.08*float64(j)))
	}
}

// ---- flash --------------------------------------------------------------------

type flashLayer struct {
	p     Params
	color Color
}

func (f *flashLayer) Prepare(c *Context, p Params, _ *RNG) error {
	f.p, f.color = p, c.Color(p.S("color"))
	return nil
}

func (f *flashLayer) Render(c *Context, f0 *Frame, i int, t float64, w *Working) {
	L := w.Light()
	ph := math.Mod(t-f.p.F("phase"), 1.0)
	if ph > 0.5 {
		ph -= 1
	}
	dt := math.Abs(ph)
	half := f.p.F("width") / 2
	if dt >= half {
		return
	}
	env := math.Pow(1-dt/half, f.p.F("sharp")) * f.p.F("strength")
	for k, a := range f0.A {
		if a < 0.01 {
			continue
		}
		e := env * float64(a*a)
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*f.color.V[ch])
		}
	}
}
