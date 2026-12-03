package engine

import "math"

// "燃向" effects: loud, readable at small sizes and deliberately a little
// over the top.  They all add light, use t = i/N only, and are periodic over
// the loop.

func init() {
	register(&LayerType{
		Type: "burst", Label: "爆光星芒", Group: "燃向",
		Help: "在画面最亮的几个点上周期炸出四芒星和中心闪光",
		Params: []ParamSpec{
			{Key: "count", Label: "星芒数量", Type: "int", Min: 1, Max: 8, Step: 1, Default: 3},
			{Key: "speed", Label: "每圈爆闪次数", Type: "int", Min: 1, Max: 4, Step: 1, Default: 2},
			{Key: "size", Label: "核心大小", Type: "float", Min: 0.5, Max: 6, Step: 0.1, Default: 1.2},
			{Key: "length", Label: "星芒长度", Type: "float", Min: 8, Max: 120, Step: 1, Default: 30},
			{Key: "spacing", Label: "分布间距", Type: "float", Min: 8, Max: 160, Step: 1, Default: 36, Help: "两个星芒之间至少隔多少像素"},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.0},
			{Key: "color", Label: "颜色", Type: "color", Default: "#fff0a6"},
		},
		New: func() Layer { return &burstLayer{} },
	})
	register(&LayerType{
		Type: "shockwave", Label: "爆裂冲击波", Group: "燃向",
		Help: "从主体中心连续炸开椭圆冲击环，带一圈放射状碎光",
		Params: []ParamSpec{
			{Key: "count", Label: "每圈几次", Type: "int", Min: 1, Max: 3, Step: 1, Default: 2},
			{Key: "speed", Label: "每圈波次", Type: "int", Min: 1, Max: 4, Step: 1, Default: 1},
			{Key: "scale", Label: "最大范围", Type: "float", Min: 0.5, Max: 3, Step: 0.01, Default: 1.45},
			{Key: "width", Label: "环宽", Type: "float", Min: 1, Max: 30, Step: 0.5, Default: 6},
			{Key: "aspect", Label: "横向拉伸", Type: "float", Min: 0.5, Max: 2.2, Step: 0.01, Default: 1.5},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.0},
			{Key: "color", Label: "颜色", Type: "color", Default: "#ffd36a"},
		},
		New: func() Layer { return &shockwaveLayer{} },
	})
	register(&LayerType{
		Type: "speedlines", Label: "极速线", Group: "燃向",
		Help: "从画面四周向主体冲进来的放射速度线，可以单独做燃向底",
		Params: []ParamSpec{
			{Key: "count", Label: "线条数量", Type: "int", Min: 8, Max: 64, Step: 1, Default: 28},
			{Key: "speed", Label: "每圈冲几次", Type: "int", Min: 1, Max: 4, Step: 1, Default: 2},
			{Key: "length", Label: "线长", Type: "float", Min: 20, Max: 300, Step: 1, Default: 115},
			{Key: "width", Label: "线宽", Type: "float", Min: 0.5, Max: 12, Step: 0.1, Default: 2.2},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.8},
			{Key: "color", Label: "颜色", Type: "color", Default: "#ffffff"},
		},
		New: func() Layer { return &speedlinesLayer{} },
	})
	register(&LayerType{
		Type: "fireaura", Label: "烈焰气场", Group: "燃向",
		Help: "整圈轮廓往上窜火舌，核心白黄、外焰橙红；换颜色可做魔焰 / 冰焰 / 金焰",
		Params: []ParamSpec{
			{Key: "height", Label: "火焰高度", Type: "float", Min: 4, Max: 120, Step: 1, Default: 34, Help: "火舌能往上窜多少像素"},
			{Key: "spread", Label: "外扩宽度", Type: "float", Min: 1, Max: 30, Step: 0.5, Default: 7, Help: "轮廓左右和下方的火焰厚度"},
			{Key: "scale", Label: "火舌粗细", Type: "float", Min: 2, Max: 40, Step: 0.5, Default: 8},
			{Key: "turbulence", Label: "翻滚程度", Type: "float", Min: 0, Max: 1.5, Step: 0.01, Default: 0.85},
			{Key: "speed", Label: "每圈升腾次数", Type: "int", Min: 1, Max: 6, Step: 1, Default: 2},
			{Key: "inner", Label: "压在字上", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.25, Help: "火焰盖到字边缘内侧的程度"},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.25},
			{Key: "color", Label: "外焰", Type: "color", Default: "#ff3a0a"},
			{Key: "mid", Label: "中焰", Type: "color", Default: "#ff9d1c"},
			{Key: "core", Label: "焰心", Type: "color", Default: "#fff1b0"},
		},
		New: func() Layer { return &fireauraLayer{} },
	})
	register(&LayerType{
		Type: "thunder", Label: "天雷裂空", Group: "燃向",
		Help: "分叉的粗闪电横穿整个字，带电光外晕，劈中时主体跟着爆闪",
		Params: []ParamSpec{
			{Key: "count", Label: "落雷数量", Type: "int", Min: 1, Max: 6, Step: 1, Default: 3},
			{Key: "segments", Label: "锯齿段数", Type: "int", Min: 4, Max: 24, Step: 1, Default: 14},
			{Key: "jitter", Label: "锯齿幅度", Type: "float", Min: 3, Max: 60, Step: 1, Default: 12},
			{Key: "width", Label: "闪电线宽", Type: "float", Min: 0.5, Max: 4, Step: 0.1, Default: 1.6},
			{Key: "size", Label: "命中爆闪", Type: "float", Min: 0.5, Max: 8, Step: 0.1, Default: 2.6},
			{Key: "speed", Label: "每圈落雷次数", Type: "int", Min: 1, Max: 4, Step: 1, Default: 2},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 4, Step: 0.01, Default: 1.2},
			{Key: "color", Label: "电弧颜色", Type: "color", Default: "#9fd8ff"},
		},
		New: func() Layer { return &thunderLayer{} },
	})
	register(&LayerType{
		Type: "vortex", Label: "能量漩涡", Group: "燃向",
		Help: "绕主体旋转的多臂能量漩涡，颜色会从主色过渡到高光色",
		Params: []ParamSpec{
			{Key: "arms", Label: "漩涡臂数", Type: "int", Min: 2, Max: 7, Step: 1, Default: 3},
			{Key: "twist", Label: "扭转程度", Type: "float", Min: 0.2, Max: 4, Step: 0.1, Default: 1.4},
			{Key: "radius", Label: "漩涡半径", Type: "float", Min: 0.6, Max: 2.2, Step: 0.01, Default: 1.35},
			{Key: "sharp", Label: "锐度", Type: "float", Min: 1, Max: 8, Step: 0.1, Default: 3},
			{Key: "speed", Label: "每圈转数", Type: "int", Min: -3, Max: 3, Step: 1, Default: 1, Help: "整数才能首尾无缝"},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.9},
			{Key: "color", Label: "主色", Type: "color", Default: "#8b5cff"},
			{Key: "core", Label: "高光色", Type: "color", Default: "#66e0ff"},
		},
		New: func() Layer { return &vortexLayer{} },
	})
	register(&LayerType{
		Type: "runes", Label: "符文法阵", Group: "燃向",
		Help: "主体外围旋转的刻度法阵，带两层光环和符文般的明暗切分",
		Params: []ParamSpec{
			{Key: "rings", Label: "法阵层数", Type: "int", Min: 1, Max: 3, Step: 1, Default: 2},
			{Key: "runes", Label: "符文数", Type: "int", Min: 8, Max: 64, Step: 1, Default: 24},
			{Key: "radius", Label: "法阵半径", Type: "float", Min: 0.8, Max: 2.2, Step: 0.01, Default: 1.25},
			{Key: "width", Label: "环线宽度", Type: "float", Min: 0.01, Max: 0.12, Step: 0.005, Default: 0.035},
			{Key: "speed", Label: "每圈转数", Type: "int", Min: -3, Max: 3, Step: 1, Default: 1, Help: "整数才能首尾无缝"},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 0.8},
			{Key: "color", Label: "颜色", Type: "color", Default: "#65d8ff"},
		},
		New: func() Layer { return &runesLayer{} },
	})
	register(&LayerType{
		Type: "meteor", Label: "流星拖尾", Group: "燃向",
		Help: "几条斜向流星从画面外侧划过，适合做燃向背景的运动感",
		Params: []ParamSpec{
			{Key: "count", Label: "流星数量", Type: "int", Min: 2, Max: 20, Step: 1, Default: 8},
			{Key: "speed", Label: "每圈划过次数", Type: "int", Min: 1, Max: 4, Step: 1, Default: 2},
			{Key: "length", Label: "拖尾长度", Type: "float", Min: 20, Max: 220, Step: 1, Default: 75},
			{Key: "width", Label: "拖尾宽度", Type: "float", Min: 0.3, Max: 4, Step: 0.1, Default: 1.2},
			{Key: "angle", Label: "飞行角度", Type: "float", Min: 10, Max: 80, Step: 1, Default: 36},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.0},
			{Key: "color", Label: "颜色", Type: "color", Default: "#b9e7ff"},
		},
		New: func() Layer { return &meteorLayer{} },
	})
	register(&LayerType{
		Type: "beam", Label: "冲天光柱", Group: "燃向",
		Help: "爆极品时的冲天光柱：白色亮芯 + 彩色柱体 + 宽柔光三层，底部光盘，柱内光点上升",
		Params: []ParamSpec{
			{Key: "count", Label: "光柱数量", Type: "int", Min: 1, Max: 7, Step: 1, Default: 3},
			{Key: "width", Label: "柱体宽度", Type: "float", Min: 3, Max: 80, Step: 0.5, Default: 22},
			{Key: "spread", Label: "左右分布", Type: "float", Min: 0, Max: 1.2, Step: 0.01, Default: 0.7, Help: "光柱占主体宽度的比例；0 = 全部在中间"},
			{Key: "sparks", Label: "上升光点", Type: "int", Min: 0, Max: 40, Step: 1, Default: 10, Help: "每根光柱"},
			{Key: "speed", Label: "每圈流动次数", Type: "int", Min: 1, Max: 6, Step: 1, Default: 2},
			{Key: "pulse", Label: "呼吸", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.3},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.1},
			{Key: "color", Label: "颜色", Type: "color", Default: "#ffc928"},
		},
		New: func() Layer { return &beamLayer{} },
	})
}

// ---- shared helpers ----------------------------------------------------------

type hypePoint struct{ x, y float64 }

func phase01(x float64) float64 {
	x -= math.Floor(x)
	return x
}

func sampleLUT(lut []float32, u float64) float64 {
	u = phase01(u) * float64(len(lut))
	i := int(u) % len(lut)
	f := u - math.Floor(u)
	v := float64(lut[i])*(1-f) + float64(lut[(i+1)%len(lut)])*f
	return v
}

func hypeAnchors(c *Context, count, spacing int) []hypePoint {
	used := make([]bool, c.W*c.H)
	var out []hypePoint
	for n := 0; n < count; n++ {
		best, score := -1, 0.0
		for k, a := range c.Stable {
			if used[k] || a < 0.2 {
				continue
			}
			s := float64(a) * c.LumMean[k]
			if s > score {
				best, score = k, s
			}
		}
		if best < 0 {
			break
		}
		x, y := best%c.W, best/c.W
		out = append(out, hypePoint{float64(x), float64(y)})
		r := max(4, spacing)
		for yy := max(0, y-r); yy <= min(c.H-1, y+r); yy++ {
			for xx := max(0, x-r); xx <= min(c.W-1, x+r); xx++ {
				used[yy*c.W+xx] = true
			}
		}
	}
	if len(out) == 0 {
		x, y := centerOf(c)
		out = append(out, hypePoint{x, y})
	}
	return out
}

func hypeEdges(c *Context) []int {
	in := silhouetteMask(c.Stable, c.W, c.H, 0.5)
	var edges []int
	for y := 1; y < c.H-1; y++ {
		for x := 1; x < c.W-1; x++ {
			k := y*c.W + x
			if !in[k] {
				continue
			}
			if !in[k-1] || !in[k+1] || !in[k-c.W] || !in[k+c.W] {
				edges = append(edges, k)
			}
		}
	}
	return edges
}

func samplePoints(points []int, count int) []int {
	if len(points) <= count || count <= 0 {
		return points
	}
	out := make([]int, 0, count)
	step := float64(len(points)) / float64(count)
	for i := 0; i < count; i++ {
		out = append(out, points[int(float64(i)*step)])
	}
	return out
}

// borderFade is 0 at the canvas border and 1 from m px inward.
func borderFade(W, H, x, y int, m float64) float64 {
	d := float64(min(min(x, W-1-x), min(y, H-1-y)))
	return smoothstep01(d / m)
}

// streakLine adds a soft, optionally tapered line into Light.
func streakLine(L *Light, x0, y0, x1, y1, width float64, color [3]float64, gain float64) {
	if gain <= 0 || width <= 0 {
		return
	}
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	if l2 < 1e-9 {
		stampOriented(L, x0, y0, 0, width*2.5, width*1.6, color, gain)
		return
	}
	m := width*2.5 + 1
	xmin, xmax := max(0, int(math.Floor(math.Min(x0, x1)-m))), min(L.W-1, int(math.Ceil(math.Max(x0, x1)+m)))
	ymin, ymax := max(0, int(math.Floor(math.Min(y0, y1)-m))), min(L.H-1, int(math.Ceil(math.Max(y0, y1)+m)))
	for y := ymin; y <= ymax; y++ {
		for x := xmin; x <= xmax; x++ {
			px, py := float64(x)-x0, float64(y)-y0
			u := (px*dx + py*dy) / l2
			if u < -0.02 || u > 1.02 {
				continue
			}
			u = max(0, min(1, u))
			qx, qy := px-u*dx, py-u*dy
			q := math.Hypot(qx, qy) / width
			ends := math.Sqrt(math.Max(0, math.Sin(math.Pi*u)))
			e := math.Exp(-q*q) * ends * gain
			if e < 1e-4 {
				continue
			}
			e *= borderFade(L.W, L.H, x, y, 12)
			k := y*L.W + x
			for ch := 0; ch < 3; ch++ {
				L.add(k, ch, e*color[ch])
			}
		}
	}
}

// ---- burst -------------------------------------------------------------------

type burstLayer struct {
	p       Params
	color   Color
	anchors []hypePoint
}

func (b *burstLayer) Prepare(c *Context, p Params, _ *RNG) error {
	b.p, b.color = p, c.Color(p.S("color"))
	b.anchors = hypeAnchors(c, p.I("count"), int(p.F("spacing")))
	return nil
}

func (b *burstLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	speed := float64(b.p.I("speed"))
	size, length := b.p.F("size"), b.p.F("length")
	white := [3]float64{1, 1, 1}
	for j, a := range b.anchors {
		u := phase01(speed*t + float64(j)/float64(len(b.anchors)))
		env := math.Pow(max(0, math.Cos(tau*u)), 6)
		if env < 0.01 {
			continue
		}
		gain := b.p.F("strength") * env
		scale := 0.4 + 0.6*env
		// coloured halo, then a long main cross and a short diagonal cross
		stampOriented(L, a.x, a.y, 0, size*5*scale, size*5*scale, b.color.V, gain*0.35)
		for n, ang := range []float64{0, math.Pi / 2, math.Pi / 4, 3 * math.Pi / 4} {
			ln := length * scale
			if n >= 2 {
				ln *= 0.45
			}
			ca, sa := math.Cos(ang), math.Sin(ang)
			streakLine(L, a.x-ca*ln, a.y-sa*ln, a.x+ca*ln, a.y+sa*ln, size*0.9, b.color.V, gain*0.55)
			streakLine(L, a.x-ca*ln*0.7, a.y-sa*ln*0.7, a.x+ca*ln*0.7, a.y+sa*ln*0.7, size*0.35, white, gain*0.7)
		}
		stampOriented(L, a.x, a.y, 0, size*1.6*scale, size*1.6*scale, white, gain)
	}
}

// ---- shockwave ---------------------------------------------------------------

type shockwaveLayer struct {
	p       Params
	color   Color
	cx, cy  float64
	maxR, w float64
}

func (s *shockwaveLayer) Prepare(c *Context, p Params, _ *RNG) error {
	s.p, s.color = p, c.Color(p.S("color"))
	s.cx, s.cy = centerOf(c)
	span := math.Hypot(float64(c.BX1-c.BX0), float64(c.BY1-c.BY0))
	s.w = p.F("width")
	s.maxR = math.Max(60, span*0.55*p.F("scale"))
	// keep the full ellipse on the canvas horizontally; vertically it may run
	// off, where borderFade hides it
	side := math.Min(s.cx, float64(c.W-1)-s.cx) - 3*s.w
	s.maxR = math.Max(20, math.Min(s.maxR, side/p.F("aspect")))
	return nil
}

func (s *shockwaveLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	count, speed := s.p.I("count"), float64(s.p.I("speed"))
	aspect, str := s.p.F("aspect"), s.p.F("strength")
	for k := 0; k < count; k++ {
		u := phase01(speed*t + float64(k)/float64(count))
		if u > 0.86 {
			continue
		}
		ease := 1 - math.Pow(1-u, 3)
		rr := s.maxR * ease
		env := math.Pow(1-u, 1.25) * str
		if env < 1e-3 {
			continue
		}
		bw := s.w * (0.5 + 1.2*u)
		outer := rr + bw*3
		for y := max(0, int(s.cy-outer)-1); y <= min(c.H-1, int(s.cy+outer)+1); y++ {
			for x := max(0, int(s.cx-outer*aspect)-1); x <= min(c.W-1, int(s.cx+outer*aspect)+1); x++ {
				dx, dy := (float64(x)-s.cx)/aspect, float64(y)-s.cy
				dd := math.Hypot(dx, dy)
				if dd < rr-bw*3 || dd > outer {
					continue
				}
				q := (dd - rr) / bw
				ring := math.Exp(-q * q)
				// rough, irregular wave edge rather than a perfect circle
				ang := math.Atan2(dy, dx)
				ring *= 0.75 + 0.25*math.Sin(ang*11+float64(k)*1.7)
				e := ring * env * (1 - 0.75*float64(c.Stable[y*c.W+x])) * borderFade(c.W, c.H, x, y, 18)
				if e < 1e-4 {
					continue
				}
				kk := y*c.W + x
				for ch := 0; ch < 3; ch++ {
					L.add(kk, ch, e*s.color.V[ch])
				}
			}
		}
		if u < 0.34 {
			// short radial debris around the expanding front
			for j := 0; j < 14; j++ {
				ang := tau*float64(j)/14 + float64(k)
				ca, sa := math.Cos(ang), math.Sin(ang)
				x0, y0 := s.cx+ca*rr*aspect, s.cy+sa*rr
				ln := (8 + 18*u) * (0.5 + 0.5*math.Sin(ang*7))
				streakLine(L, x0, y0, x0+ca*ln*aspect, y0+sa*ln, 0.8+1.2*u, s.color.V, env*0.35)
			}
		}
	}
}

// ---- speed lines -------------------------------------------------------------

type speedLine struct {
	phase, ax, ay, bx, by float64
}

type speedlinesLayer struct {
	p     Params
	color Color
	lines []speedLine
}

func (s *speedlinesLayer) Prepare(c *Context, p Params, rng *RNG) error {
	s.p, s.color = p, c.Color(p.S("color"))
	cx, cy := centerOf(c)
	n := p.I("count")
	length := p.F("length")
	base := math.Min(float64(c.W), float64(c.H))
	s.lines = make([]speedLine, n)
	for i := range s.lines {
		ang := rng.Uniform(0, tau)
		r0 := base * rng.Uniform(0.46, 0.72)
		ca, sa := math.Cos(ang), math.Sin(ang)
		s.lines[i] = speedLine{phase: rng.Random(), ax: cx + ca*r0, ay: cy + sa*r0,
			bx: cx + ca*(r0+length), by: cy + sa*(r0+length)}
	}
	return nil
}

func (s *speedlinesLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	speed := float64(s.p.I("speed"))
	str, width := s.p.F("strength"), s.p.F("width")
	for _, line := range s.lines {
		u := phase01(speed*t + line.phase)
		env := math.Pow(math.Sin(math.Pi*u), 0.65) * str
		if env < 0.01 {
			continue
		}
		x0 := line.ax + (line.bx-line.ax)*u
		y0 := line.ay + (line.by-line.ay)*u
		x1 := line.ax + (line.bx-line.ax)*(u+0.25)
		y1 := line.ay + (line.by-line.ay)*(u+0.25)
		streakLine(L, x0, y0, x1, y1, width, s.color.V, env*0.85)
	}
}

// ---- fire aura ---------------------------------------------------------------

// periodicNoise is value noise whose lattice wraps every py cells along y, so
// scrolling it by an integer multiple of py per loop is seamless.
func latticeHash(x, y, seed int) float64 {
	h := uint32(x*374761393+y*668265263) ^ uint32(seed*2246822519)
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0xffffff)
}

func periodicNoise(x, y float64, py, seed int) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	fx = fx * fx * (3 - 2*fx)
	fy = fy * fy * (3 - 2*fy)
	ix, iy := int(x0), int(y0)
	wy := func(v int) int {
		v %= py
		if v < 0 {
			v += py
		}
		return v
	}
	y0w, y1w := wy(iy), wy(iy+1)
	v00 := latticeHash(ix, y0w, seed)
	v10 := latticeHash(ix+1, y0w, seed)
	v01 := latticeHash(ix, y1w, seed)
	v11 := latticeHash(ix+1, y1w, seed)
	return (v00*(1-fx)+v10*fx)*(1-fy) + (v01*(1-fx)+v11*fx)*fy
}

type fireauraLayer struct {
	p                Params
	color, mid, core Color
	idx              []int32
	base             []float32 // 1 at the edge, 0 at the flame's reach
	seed             int
}

func (f *fireauraLayer) Prepare(c *Context, p Params, rng *RNG) error {
	f.p = p
	f.color, f.mid, f.core = c.Color(p.S("color")), c.Color(p.S("mid")), c.Color(p.S("core"))
	f.seed = int(rng.Uint32() & 0xffff)
	W, H := c.W, c.H
	d := signedEdgeDistance(c.Stable, W, H, 0.5)
	spread := math.Max(1, p.F("spread"))
	height := math.Max(spread, p.F("height"))
	k := float32(spread / height)
	// upward-stretched distance: climbing costs k per px, so the field reaches
	// `height` above the artwork but only `spread` beside and below it
	U := make([]float32, W*H)
	for x := 0; x < W; x++ {
		prev := float32(math.Inf(1))
		for y := H - 1; y >= 0; y-- {
			i := y*W + x
			v := max(d[i], 0)
			if d[i] <= 0 {
				v = 0
			}
			u := min(v, prev+k)
			U[i] = u
			prev = u
		}
	}
	inner := p.F("inner")
	for i := range U {
		var b float64
		if d[i] < 0 {
			// inside the artwork: only a thin rim, controlled by inner
			x := float64(-d[i]) / 2.5
			b = inner * math.Exp(-x*x)
		} else {
			b = 1 - float64(U[i])/spread
		}
		if b <= 0.005 {
			continue
		}
		f.idx = append(f.idx, int32(i))
		f.base = append(f.base, float32(min(1, b)))
	}
	return nil
}

func (f *fireauraLayer) Render(c *Context, frame *Frame, i int, t float64, w *Working) {
	L := w.Light()
	W := c.W
	sc := math.Max(1, f.p.F("scale"))
	turb := f.p.F("turbulence")
	str := f.p.F("strength")
	speed := float64(f.p.I("speed"))
	const py = 8
	off := speed * t * py
	for j, k := range f.idx {
		x, y := float64(int(k)%W), float64(int(k)/W)
		b := float64(f.base[j])
		// tall flame tongues: noise stretched vertically and scrolling up
		nx, ny := x/sc, y/(sc*1.9)
		warp := 0.6 * (periodicNoise(nx*0.5+7.3, ny*0.5+off*0.5, py/2, f.seed+3) - 0.5)
		n := 0.65*periodicNoise(nx+warp, ny+off, py, f.seed) +
			0.35*periodicNoise(2*nx+warp, 2*ny+2*off, 2*py, f.seed+1)
		v := b*1.35 - (1-n)*turb
		if v <= 0 {
			continue
		}
		v = min(1, v)
		v = v * v * (3 - 2*v)
		hot := smoothstep01((v - 0.55) / 0.45)
		warm := smoothstep01(v / 0.6)
		e := str * v
		for ch := 0; ch < 3; ch++ {
			col := f.color.V[ch] + (f.mid.V[ch]-f.color.V[ch])*warm
			col += (f.core.V[ch] - col) * hot
			L.add(int(k), ch, e*col)
		}
	}
}

// ---- thunder -----------------------------------------------------------------

type thunderBolt struct {
	phase  float64
	main   []hypePoint
	branch [][]hypePoint
	target hypePoint
}

type thunderLayer struct {
	p     Params
	color Color
	bolts []thunderBolt
}

func (t *thunderLayer) Prepare(c *Context, p Params, rng *RNG) error {
	t.p, t.color = p, c.Color(p.S("color"))
	n := p.I("count")
	segs := max(3, p.I("segments"))
	jitter := p.F("jitter")
	bw := float64(c.BX1 - c.BX0)
	bh := float64(c.BY1 - c.BY0)
	pad := math.Min(bw*0.12, math.Min(float64(c.BX0), float64(c.W-1-c.BX1)))
	t.bolts = make([]thunderBolt, n)
	for i := range t.bolts {
		// Arcs that tear across the whole title: on a small sprite a bolt
		// from the sky is mostly hidden behind the artwork, a horizontal arc
		// reads clearly against the dark background above and below it.
		sx, ex := float64(c.BX0)-pad, float64(c.BX1)+pad
		if i%2 == 1 {
			sx, ex = ex, sx
		}
		sy := float64(c.BY0) + bh*rng.Uniform(0.0, 1.0)
		ey := float64(c.BY0) + bh*rng.Uniform(0.0, 1.0)
		main := make([]hypePoint, segs+1)
		for j := 0; j <= segs; j++ {
			u := float64(j) / float64(segs)
			x := sx + (ex-sx)*u
			y := sy + (ey-sy)*u
			if j > 0 && j < segs {
				x += rng.Uniform(-jitter*0.3, jitter*0.3)
				y += rng.Uniform(-jitter, jitter)
			}
			main[j] = hypePoint{x, y}
		}
		var branch [][]hypePoint
		for b := 1; b < segs; b += 3 {
			from := main[b]
			dir := 1.0
			if rng.Random() < 0.5 {
				dir = -1
			}
			bp := []hypePoint{from}
			x, y := from.x, from.y
			for j := 0; j < 3; j++ {
				x += rng.Uniform(-jitter*0.6, jitter*0.6)
				y += dir * rng.Uniform(jitter*0.35, jitter*0.8)
				bp = append(bp, hypePoint{x, y})
			}
			branch = append(branch, bp)
		}
		t.bolts[i] = thunderBolt{phase: rng.Random(), main: main, branch: branch, target: main[segs/2]}
	}
	return nil
}

func (t *thunderLayer) Render(c *Context, frame *Frame, i int, t0 float64, w *Working) {
	L := w.Light()
	speed := float64(t.p.I("speed"))
	width, size, str := t.p.F("width"), t.p.F("size"), t.p.F("strength")
	white := [3]float64{1, 1, 1}
	flash := 0.0
	for _, b := range t.bolts {
		// strike: full brightness at once, flicker while it decays over
		// ~22% of each sub-cycle
		u := phase01(speed*t0 + b.phase)
		const hold = 0.22
		if u > hold {
			continue
		}
		x := u / hold
		env := math.Pow(1-x, 0.8) * (0.65 + 0.35*math.Cos(tau*x*3))
		flash = math.Max(flash, env)
		for j := 1; j < len(b.main); j++ {
			p0, p1 := b.main[j-1], b.main[j]
			streakLine(L, p0.x, p0.y, p1.x, p1.y, width*5, t.color.V, env*str*0.28)
			streakLine(L, p0.x, p0.y, p1.x, p1.y, width*1.6, t.color.V, env*str*0.9)
			streakLine(L, p0.x, p0.y, p1.x, p1.y, width*0.55, white, env*str)
		}
		for _, path := range b.branch {
			for j := 1; j < len(path); j++ {
				p0, p1 := path[j-1], path[j]
				streakLine(L, p0.x, p0.y, p1.x, p1.y, width*2.5, t.color.V, env*str*0.18)
				streakLine(L, p0.x, p0.y, p1.x, p1.y, width*0.8, t.color.V, env*str*0.7)
				streakLine(L, p0.x, p0.y, p1.x, p1.y, width*0.3, white, env*str*0.6)
			}
		}
		for _, end := range []hypePoint{b.main[0], b.main[len(b.main)-1]} {
			stampOriented(L, end.x, end.y, 0, size*2.4, size*2.4, t.color.V, env*str*0.7)
			stampOriented(L, end.x, end.y, 0, size*0.9, size*0.9, white, env*str*0.8)
		}
	}
	if flash > 0 {
		// the artwork itself lights up while a bolt is live
		g := flash * str * 0.22
		for k, a := range c.Stable {
			if a < 0.05 {
				continue
			}
			e := g * float64(a)
			for ch := 0; ch < 3; ch++ {
				L.add(k, ch, e*(0.5*t.color.V[ch]+0.5))
			}
		}
	}
}

// ---- vortex ------------------------------------------------------------------

type vortexLayer struct {
	p     Params
	color Color
	core  Color
	phase []float32
	env   []float32
	lut   []float32
}

func (v *vortexLayer) Prepare(c *Context, p Params, _ *RNG) error {
	v.p, v.color, v.core = p, c.Color(p.S("color")), c.Color(p.S("core"))
	cx, cy := centerOf(c)
	rx := math.Min(math.Max(30, float64(c.BX1-c.BX0)*0.5*p.F("radius")), float64(c.W)*0.46)
	ry := math.Min(math.Max(20, float64(c.BY1-c.BY0)*0.5*p.F("radius")), float64(c.H)*0.46)
	arms := float64(p.I("arms"))
	twist := p.F("twist")
	v.phase = make([]float32, c.W*c.H)
	v.env = make([]float32, c.W*c.H)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
			q := math.Hypot(dx, dy)
			ang := math.Atan2(dy, dx) / tau
			k := y*c.W + x
			v.phase[k] = float32(phase01(arms*ang + twist*q))
			env := smoothstep01((q - 0.28) / 0.28)
			env *= 1 - smoothstep01((q-0.85)/0.45)
			v.env[k] = float32(env * borderFade(c.W, c.H, x, y, 28))
		}
	}
	v.lut = make([]float32, 512)
	sharp := p.F("sharp")
	for i := range v.lut {
		v.lut[i] = float32(math.Pow(max(0, math.Cos(tau*float64(i)/float64(len(v.lut)))), sharp))
	}
	return nil
}

func (v *vortexLayer) Render(c *Context, frame *Frame, i int, t float64, w *Working) {
	L := w.Light()
	speed, str := float64(v.p.I("speed")), v.p.F("strength")
	for k, ph := range v.phase {
		val := sampleLUT(v.lut, float64(ph)-speed*t)
		env := float64(v.env[k])
		if val < 1e-4 || env < 1e-5 {
			continue
		}
		e := val * env * str
		mix := val * val * 0.45
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*(v.color.V[ch]*(1-mix)+v.core.V[ch]*mix))
		}
	}
}

// ---- runes -------------------------------------------------------------------

type runesLayer struct {
	p     Params
	color Color
	q     []float32
	theta []float32
	lut   []float32
	rmax  float64
}

func (r *runesLayer) Prepare(c *Context, p Params, _ *RNG) error {
	r.p, r.color = p, c.Color(p.S("color"))
	cx, cy := centerOf(c)
	rx := math.Min(math.Max(30, float64(c.BX1-c.BX0)*0.5*p.F("radius")), float64(c.W)*0.36)
	ry := math.Min(math.Max(20, float64(c.BY1-c.BY0)*0.5*p.F("radius")), float64(c.H)*0.36)
	r.q = make([]float32, c.W*c.H)
	r.theta = make([]float32, c.W*c.H)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry
			k := y*c.W + x
			r.q[k] = float32(math.Hypot(dx, dy))
			r.theta[k] = float32(phase01(math.Atan2(dy, dx) / tau))
		}
	}
	r.rmax = 1.05 + 0.18*float64(p.I("rings"))
	r.lut = make([]float32, 512)
	for i := range r.lut {
		r.lut[i] = float32(math.Pow(max(0, math.Cos(tau*float64(i)/float64(len(r.lut)))), 8))
	}
	return nil
}

func (r *runesLayer) Render(c *Context, frame *Frame, i int, t float64, w *Working) {
	L := w.Light()
	rings, runes := r.p.I("rings"), float64(r.p.I("runes"))
	width, speed, str := r.p.F("width"), float64(r.p.I("speed")), r.p.F("strength")
	limit := r.rmax + 0.35
	for k, q := range r.q {
		qv := float64(q)
		if qv > limit {
			continue
		}
		e := 0.0
		for ring := 0; ring < rings; ring++ {
			rr := 1.05 + float64(ring)*0.18
			x := (qv - rr) / width
			band := math.Exp(-x * x)
			if band < 1e-4 {
				continue
			}
			idx := float64(r.theta[k])*runes + speed*t + float64(ring)*0.31
			tick := sampleLUT(r.lut, idx)
			e += band * (0.22 + 0.78*tick)
		}
		if e < 1e-4 {
			continue
		}
		e *= borderFade(c.W, c.H, k%c.W, k/c.W, 20)
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*str*r.color.V[ch])
		}
	}
}

// ---- meteors -----------------------------------------------------------------

type meteorParticle struct {
	phase, speed, x0, y0, dx, dy, length, width float64
}

type meteorLayer struct {
	p       Params
	color   Color
	meteors []meteorParticle
}

func (m *meteorLayer) Prepare(c *Context, p Params, rng *RNG) error {
	m.p, m.color = p, c.Color(p.S("color"))
	n := p.I("count")
	m.meteors = make([]meteorParticle, n)
	ang := p.F("angle") * math.Pi / 180
	for i := range m.meteors {
		a := ang + rng.Uniform(-0.35, 0.35)
		x0 := rng.Uniform(-0.35, 0.8) * float64(c.W)
		y0 := rng.Uniform(-0.45, 0.15) * float64(c.H)
		m.meteors[i] = meteorParticle{phase: rng.Random(), speed: 1, x0: x0, y0: y0,
			dx: math.Cos(a) * float64(c.W) * 1.5, dy: math.Sin(a) * float64(c.H) * 1.5,
			length: p.F("length") * rng.Uniform(0.6, 1.3), width: p.F("width")}
	}
	return nil
}

func (m *meteorLayer) Render(c *Context, frame *Frame, i int, t float64, w *Working) {
	L := w.Light()
	speed := float64(m.p.I("speed"))
	str, ang := m.p.F("strength"), m.p.F("angle")*math.Pi/180
	for j, q := range m.meteors {
		u := phase01(speed*t + q.phase)
		env := math.Pow(math.Sin(math.Pi*u), 0.7)
		if env < 0.02 {
			continue
		}
		x := q.x0 + q.dx*u
		y := q.y0 + q.dy*u
		ln := q.length * (0.5 + 0.5*env)
		tx, ty := x-math.Cos(ang)*ln, y-math.Sin(ang)*ln
		streakLine(L, tx, ty, x, y, q.width, m.color.V, env*str*0.8)
		stampOriented(L, x, y, ang, q.width*2.4, q.width*1.4, m.color.V, env*str)
		_ = j
	}
}

// ---- drop pillars --------------------------------------------------------------

type beamPillar struct {
	x, w, phase float64
	sparks      []hypePoint // x offset in widths, phase
}

type beamLayer struct {
	p       Params
	color   Color
	base    float64
	pillars []beamPillar
}

func (b *beamLayer) Prepare(c *Context, p Params, rng *RNG) error {
	b.p, b.color = p, c.Color(p.S("color"))
	n := p.I("count")
	cx, _ := centerOf(c)
	half := float64(c.BX1-c.BX0) * 0.5 * p.F("spread")
	b.base = math.Min(float64(c.H-1)-6, float64(c.BY1)-float64(c.BY1-c.BY0)*0.12)
	b.pillars = make([]beamPillar, n)
	for i := range b.pillars {
		u := 0.0
		if n > 1 {
			u = float64(i)/float64(n-1)*2 - 1
		}
		// the middle pillar is the widest, like a drop of the best quality
		wf := 1 - 0.35*math.Abs(u)
		pl := beamPillar{x: cx + u*half, w: p.F("width") * wf, phase: rng.Random()}
		for s := 0; s < p.I("sparks"); s++ {
			pl.sparks = append(pl.sparks, hypePoint{rng.Uniform(-0.7, 0.7), rng.Random()})
		}
		b.pillars[i] = pl
	}
	return nil
}

func (b *beamLayer) Render(c *Context, frame *Frame, i int, t float64, w *Working) {
	L := w.Light()
	str := b.p.F("strength")
	speed := float64(b.p.I("speed"))
	pulse := b.p.F("pulse")
	white := [3]float64{1, 1, 1}
	top := 0.0
	height := math.Max(1, b.base-top)
	for _, pl := range b.pillars {
		breath := 1 - pulse*0.5*(1+math.Cos(tau*(t+pl.phase)))
		g := str * breath
		reach := pl.w * 3.2
		x0, x1 := max(0, int(pl.x-reach)), min(c.W-1, int(pl.x+reach)+1)
		for y := 0; y < c.H; y++ {
			fy := float64(y)
			// fade in at the top of the canvas, solid down to the base, then
			// a short soft end under the base
			v := smoothstep01(fy / (float64(c.H) * 0.22))
			if fy > b.base {
				q := (fy - b.base) / 6
				v *= math.Exp(-q * q)
			}
			if v < 1e-3 {
				continue
			}
			rel := (b.base - fy) / height // 0 at base, 1 at top
			// bright at the base, a little thinner and dimmer upward
			wy := pl.w * (1 - 0.25*max(0, rel))
			flow := 0.82 + 0.18*math.Sin(tau*(fy/18+speed*t+pl.phase))
			for x := x0; x <= x1; x++ {
				dx := float64(x) - pl.x
				q1 := dx / (wy * 0.12)
				q2 := dx / (wy * 0.55)
				q3 := dx / (wy * 1.3)
				core := math.Exp(-q1 * q1)
				// flat-topped body so the pillar reads as a solid column
				q2s := q2 * q2
				body := math.Exp(-q2s*q2s*q2s) * flow * 1.3
				glow := math.Exp(-q3*q3) * 0.6
				// behind the artwork: the title stays readable over the pillar
				e := v * g * (1 - 0.2*max(0, rel)) * (1 - 0.95*float64(c.Stable[y*c.W+x]))
				if e*(core+body+glow) < 1e-4 {
					continue
				}
				k := y*c.W + x
				for ch := 0; ch < 3; ch++ {
					L.add(k, ch, e*(core*0.6*white[ch]+(body+glow)*b.color.V[ch]))
				}
			}
		}
		// ground disc where the pillar lands
		// small landing flare; wide discs merged into one hard horizontal bar
		stampOriented(L, pl.x, b.base, 0, pl.w*0.42, pl.w*0.26, b.color.V, g*0.35)
		stampOriented(L, pl.x, b.base, 0, pl.w*0.16, pl.w*0.12, white, g*0.35)
		for _, sp := range pl.sparks {
			u := phase01(speed*t + sp.y)
			y := b.base - u*height*0.9
			x := pl.x + sp.x*pl.w*(0.4+0.6*u)
			env := math.Sin(math.Pi*u) * g
			stampOriented(L, x, y, -math.Pi/2, 2.2, 0.7, white, env*0.9)
		}
	}
}
