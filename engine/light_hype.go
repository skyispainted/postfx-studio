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
		Type: "fireaura", Label: "烈焰气场", Group: "燃向",
		Help: "整圈轮廓往上窜火舌，核心白黄、外焰橙红；换颜色可做魔焰 / 冰焰 / 金焰",
		Params: []ParamSpec{
			{Key: "height", Label: "火焰高度", Type: "float", Min: 4, Max: 120, Step: 1, Default: 34, Help: "火舌能往上窜多少像素"},
			{Key: "spread", Label: "外扩宽度", Type: "float", Min: 1, Max: 30, Step: 0.5, Default: 7, Help: "轮廓左右和下方的火焰厚度"},
			{Key: "angle", Label: "方向", Type: "float", Min: -1, Max: 360, Step: 1, Default: -1, Help: "-1 = 全向；0 = 右、90 = 上、180 = 左、270 = 下"},
			{Key: "arc", Label: "方向范围", Type: "float", Min: 10, Max: 360, Step: 1, Default: 90, Help: "冒火扇区的宽度，两端会用平滑过渡接到不冒火区域"},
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

// strokePt is one vertex of a continuous stroke: width, gain and colour are
// interpolated along each segment.
type strokePt struct {
	x, y, w, g float64
	col        [3]float64
}

// strokePath draws a polyline as one continuous stroke.  Each pixel takes
// the strongest contribution of any segment instead of the sum, so joints
// neither gap (chained streakLines taper at both ends, which reads as a
// dashed line) nor double up.
func strokePath(L *Light, pts []strokePt) {
	if len(pts) < 2 {
		return
	}
	xmin, ymin, xmax, ymax := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		m := p.w*2.6 + 1
		xmin, xmax = math.Min(xmin, p.x-m), math.Max(xmax, p.x+m)
		ymin, ymax = math.Min(ymin, p.y-m), math.Max(ymax, p.y+m)
	}
	x0, x1 := max(0, int(math.Floor(xmin))), min(L.W-1, int(math.Ceil(xmax)))
	y0, y1 := max(0, int(math.Floor(ymin))), min(L.H-1, int(math.Ceil(ymax)))
	if x0 > x1 || y0 > y1 {
		return
	}
	bw := x1 - x0 + 1
	best := make([]float64, bw*(y1-y0+1))
	col := make([][3]float64, len(best))
	for s := 1; s < len(pts); s++ {
		a, b := pts[s-1], pts[s]
		dx, dy := b.x-a.x, b.y-a.y
		l2 := dx*dx + dy*dy
		m := math.Max(a.w, b.w)*2.6 + 1
		sx0, sx1 := max(x0, int(math.Floor(math.Min(a.x, b.x)-m))), min(x1, int(math.Ceil(math.Max(a.x, b.x)+m)))
		sy0, sy1 := max(y0, int(math.Floor(math.Min(a.y, b.y)-m))), min(y1, int(math.Ceil(math.Max(a.y, b.y)+m)))
		for y := sy0; y <= sy1; y++ {
			for x := sx0; x <= sx1; x++ {
				px, py := float64(x)-a.x, float64(y)-a.y
				u := 0.0
				if l2 > 1e-9 {
					u = max(0, min(1, (px*dx+py*dy)/l2))
				}
				w := a.w + (b.w-a.w)*u
				if w <= 1e-3 {
					continue
				}
				q := math.Hypot(px-u*dx, py-u*dy) / w
				e := math.Exp(-q*q) * (a.g + (b.g-a.g)*u)
				j := (y-y0)*bw + (x - x0)
				if e > best[j] {
					best[j] = e
					col[j] = lerp3(a.col, b.col, u)
				}
			}
		}
	}
	for j, e := range best {
		if e < 1e-4 {
			continue
		}
		x, y := x0+j%bw, y0+j/bw
		e *= borderFade(L.W, L.H, x, y, 12)
		k := y*L.W + x
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*col[j][ch])
		}
	}
}

// layeredStroke draws a wide glow, the body and a thin white core along the
// same path.
func layeredStroke(L *Light, pts []strokePt, glow, core float64) {
	g := make([]strokePt, len(pts))
	c := make([]strokePt, len(pts))
	white := [3]float64{1, 1, 1}
	for i, p := range pts {
		g[i] = strokePt{p.x, p.y, p.w * 2.4, p.g * glow, p.col}
		c[i] = strokePt{p.x, p.y, p.w * 0.32, p.g * core, white}
	}
	strokePath(L, g)
	strokePath(L, pts)
	strokePath(L, c)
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
				e := ring * env * (1 - 0.75*float64(f.A[y*c.W+x])) * borderFade(c.W, c.H, x, y, 18)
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
	seed             int
	sector           []float32
}

func (f *fireauraLayer) Prepare(c *Context, p Params, rng *RNG) error {
	f.p = p
	f.color, f.mid, f.core = c.Color(p.S("color")), c.Color(p.S("mid")), c.Color(p.S("core"))
	f.seed = int(rng.Uint32() & 0xffff)
	f.sector = auraSector(c, p.F("angle"), p.F("arc"))
	return nil
}

// auraSector returns a smooth angular mask; nil means all directions.  The
// angle is measured from +x, with 90 pointing up on screen.
func auraSector(c *Context, angle, arc float64) []float32 {
	if angle < 0 || arc >= 360 {
		return nil
	}
	cx, cy := centerOf(c)
	half := math.Max(1, arc) / 2
	feather := math.Min(35, half*0.55)
	if feather < 1 {
		feather = 1
	}
	out := make([]float32, c.W*c.H)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			a := math.Atan2(-(float64(y)-cy), float64(x)-cx) * 180 / math.Pi
			d := math.Abs(math.Mod(a-angle+540, 360) - 180)
			w := 1.0
			if d > half-feather {
				w = 1 - smoothstep01((d-(half-feather))/feather)
			}
			out[y*c.W+x] = float32(w)
		}
	}
	return out
}

// field is the flame base of the live frame: 1 at the edge, 0 at the flame's
// reach.  It follows frame i, so moving artwork never leaves a static flame
// silhouette behind.
func (f *fireauraLayer) field(c *Context, frame *Frame, i int) ([]int32, []float32) {
	W, H := c.W, c.H
	d := c.FrameEdgeDist(i, frame.A)
	spread := math.Max(1, f.p.F("spread"))
	height := math.Max(spread, f.p.F("height"))
	k := float32(spread / height)
	// upward-stretched distance: climbing costs k per px, so the field reaches
	// `height` above the artwork but only `spread` beside and below it
	U := make([]float32, W*H)
	for x := 0; x < W; x++ {
		prev := float32(math.Inf(1))
		for y := H - 1; y >= 0; y-- {
			j := y*W + x
			v := max(d[j], 0)
			u := min(v, prev+k)
			U[j] = u
			prev = u
		}
	}
	inner := f.p.F("inner")
	var idx []int32
	var base []float32
	for j := range U {
		var b float64
		if d[j] < 0 {
			// inside the artwork: only a thin rim, controlled by inner
			x := float64(-d[j]) / 2.5
			b = inner * math.Exp(-x*x)
		} else {
			b = 1 - float64(U[j])/spread
		}
		if f.sector != nil {
			b *= float64(f.sector[j])
		}
		if b <= 0.005 {
			continue
		}
		idx = append(idx, int32(j))
		base = append(base, float32(min(1, b)))
	}
	return idx, base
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
	idx, base := f.field(c, frame, i)
	for j, k := range idx {
		x, y := float64(int(k)%W), float64(int(k)/W)
		b := float64(base[j])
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
		for k, a := range frame.A {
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
