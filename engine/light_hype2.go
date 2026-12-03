package engine

import "math"

// More "燃向" effects, the loud end of legend-style web-game art: light
// wings, a coin burst, a dragon-like ribbon circling the title, a nova flash,
// rainbow neon and floating crit numbers.  All add light, depend on t = i/N
// only and are periodic over the loop.

func init() {
	register(&LayerType{
		Type: "wings", Label: "光翼", Group: "燃向",
		Help: "主体背后左右展开一对发光羽翼，会扇动，羽毛上有流光",
		Params: []ParamSpec{
			{Key: "feathers", Label: "羽毛数", Type: "int", Min: 4, Max: 16, Step: 1, Default: 9},
			{Key: "size", Label: "翼展", Type: "float", Min: 0.3, Max: 2, Step: 0.01, Default: 1, Help: "相对主体高度"},
			{Key: "width", Label: "羽毛粗细", Type: "float", Min: 0.5, Max: 8, Step: 0.1, Default: 2.6},
			{Key: "root", Label: "翼根位置", Type: "float", Min: 0, Max: 0.5, Step: 0.01, Default: 0.2, Help: "离主体左右边缘多远（主体宽度的比例）"},
			{Key: "flap", Label: "扇动幅度", Type: "float", Min: 0, Max: 30, Step: 1, Default: 9, Help: "度"},
			{Key: "speed", Label: "每圈扇动次数", Type: "int", Min: 1, Max: 4, Step: 1, Default: 2},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1},
			{Key: "color", Label: "颜色", Type: "color", Default: "#ffc23a"},
			{Key: "tip", Label: "羽尖颜色", Type: "color", Default: "#fff4c0"},
		},
		New: func() Layer { return &wingsLayer{} },
	})
	register(&LayerType{
		Type: "ribbon", Label: "龙魂环绕", Group: "燃向",
		Help: "一条蜿蜒的光带像龙一样绕着主体转，转到后面被字挡住，龙头最亮并甩出火花",
		Params: []ParamSpec{
			{Key: "count", Label: "条数", Type: "int", Min: 1, Max: 3, Step: 1, Default: 1},
			{Key: "length", Label: "身长", Type: "float", Min: 0.1, Max: 0.9, Step: 0.01, Default: 0.45, Help: "占一圈的比例"},
			{Key: "radius", Label: "环绕半径", Type: "float", Min: 0.5, Max: 1.5, Step: 0.01, Default: 0.95},
			{Key: "tilt", Label: "倾斜", Type: "float", Min: -40, Max: 40, Step: 1, Default: -12, Help: "度"},
			{Key: "wave", Label: "蜿蜒", Type: "float", Min: 0, Max: 0.3, Step: 0.01, Default: 0.1},
			{Key: "width", Label: "粗细", Type: "float", Min: 1, Max: 20, Step: 0.1, Default: 9},
			{Key: "speed", Label: "每圈转数", Type: "int", Min: -3, Max: 3, Step: 1, Default: 1},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.1},
			{Key: "color", Label: "身体颜色", Type: "color", Default: "#ff6a1a"},
			{Key: "head", Label: "龙头颜色", Type: "color", Default: "#fff0a0"},
		},
		New: func() Layer { return &ribbonLayer{} },
	})
	register(&LayerType{
		Type: "rainbow", Label: "七彩霓虹", Group: "燃向",
		Help: "贴着轮廓的七彩描边和外发光，颜色沿轮廓不停流转",
		Params: []ParamSpec{
			{Key: "width", Label: "描边宽度", Type: "float", Min: 0.5, Max: 8, Step: 0.1, Default: 2},
			{Key: "glow", Label: "外发光", Type: "float", Min: 0, Max: 2, Step: 0.01, Default: 0.6},
			{Key: "glow_size", Label: "发光范围", Type: "float", Min: 1, Max: 30, Step: 0.5, Default: 8},
			{Key: "bands", Label: "一圈几道彩虹", Type: "int", Min: 1, Max: 6, Step: 1, Default: 2},
			{Key: "speed", Label: "每圈流转", Type: "int", Min: -4, Max: 4, Step: 1, Default: 1},
			{Key: "sat", Label: "饱和", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0.9},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1},
		},
		New: func() Layer { return &rainbowLayer{} },
	})
}

func lerp3(a, b [3]float64, u float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
}

// ---- wings ---------------------------------------------------------------------

type wingsLayer struct {
	p          Params
	color, tip Color
	roots      [2]hypePoint
	span       float64
}

func (w *wingsLayer) Prepare(c *Context, p Params, _ *RNG) error {
	w.p, w.color, w.tip = p, c.Color(p.S("color")), c.Color(p.S("tip"))
	bw, bh := float64(c.BX1-c.BX0), float64(c.BY1-c.BY0)
	ry := float64(c.BY0) + bh*0.42
	off := bw * p.F("root")
	w.roots = [2]hypePoint{{float64(c.BX0) + off, ry}, {float64(c.BX1) - off, ry}}
	w.span = math.Max(10, bh*p.F("size"))
	return nil
}

func (w *wingsLayer) Render(c *Context, f *Frame, i int, t float64, wk *Working) {
	L := wk.Light()
	n := w.p.I("feathers")
	speed := float64(w.p.I("speed"))
	flap := w.p.F("flap") * math.Pi / 180 * math.Sin(tau*speed*t)
	width, str := w.p.F("width"), w.p.F("strength")
	tmp := &Light{W: L.W, H: L.H, V: make([]float32, len(L.V)), Scale: 1, Max: true}
	for side, root := range w.roots {
		dir := -1.0 // left wing points left
		if side == 1 {
			dir = 1
		}
		// back to front: long primaries first, short coverts on top
		for j := n - 1; j >= 0; j-- {
			u := float64(j) / float64(max(1, n-1)) // 0 = top feather, 1 = lowest
			// fan from steeply up to below horizontal; the top of the wing
			// flaps most
			ang := (18 + 100*u) * math.Pi / 180
			ang += flap * (1 - 0.6*u)
			ln := w.span * (1.15 - 0.6*u)
			dx, dy := dir*math.Sin(ang), -math.Cos(ang)
			// a wide, leaf-shaped blade: neighbouring feathers overlap, so
			// the wing reads as one surface
			blade := width * (2.2 + 1.6*(1-u)) * w.span / 60
			const seg = 10
			shimmer := phase01(speed*t + u*0.5)
			pts := make([]strokePt, 0, seg+1)
			for s := 0; s <= seg; s++ {
				v := float64(s) / seg
				bend := 0.28 * v * v
				x := root.x + (dx+dir*bend*0.25)*ln*v
				y := root.y + (dy+bend)*ln*v
				// leaf profile: narrow root, widest at 40%, pointed tip
				wd := blade * (0.25 + 0.75*math.Sin(math.Pi*math.Pow(v, 0.75)))
				glint := math.Exp(-math.Pow((v-shimmer)/0.1, 2))
				g := str * (0.42 + 0.22*(1-v) + 0.45*glint)
				pts = append(pts, strokePt{x, y, wd, g, lerp3(w.color.V, w.tip.V, v*v)})
			}
			// darker edge between feathers keeps them readable
			edge := make([]strokePt, len(pts))
			for k, p := range pts {
				edge[k] = strokePt{p.x, p.y, p.w * 1.18, p.g * 0.35, [3]float64{w.color.V[0] * 0.55, w.color.V[1] * 0.3, w.color.V[2] * 0.12}}
			}
			strokePath(tmp, edge)
			layeredStroke(tmp, pts, 0.22, 0.4)
		}
	}
	// wings stay behind the artwork
	for k := 0; k < L.W*L.H; k++ {
		m := 1 - 0.9*float64(f.A[k])
		for ch := 0; ch < 3; ch++ {
			if v := tmp.V[3*k+ch]; v != 0 {
				L.add(k, ch, float64(v)*m)
			}
		}
	}
}

// ---- ribbon --------------------------------------------------------------------

type ribbonLayer struct {
	p         Params
	color, hd Color
	cx, cy    float64
	rx, ry    float64
	ca, sa    float64
	phases    []float64
}

func (r *ribbonLayer) Prepare(c *Context, p Params, rng *RNG) error {
	r.p, r.color, r.hd = p, c.Color(p.S("color")), c.Color(p.S("head"))
	r.cx, r.cy = centerOf(c)
	r.rx = float64(c.BX1-c.BX0) * 0.5 * p.F("radius")
	r.ry = float64(c.BY1-c.BY0) * 0.5 * p.F("radius")
	// keep the loop on the canvas sideways
	r.rx = math.Min(r.rx, math.Min(r.cx, float64(c.W-1)-r.cx)-p.F("width")*2)
	a := p.F("tilt") * math.Pi / 180
	r.ca, r.sa = math.Cos(a), math.Sin(a)
	n := p.I("count")
	for k := 0; k < n; k++ {
		r.phases = append(r.phases, float64(k)/float64(n))
	}
	return nil
}

func (r *ribbonLayer) at(th float64) (x, y, depth float64) {
	wave := 1 + r.p.F("wave")*math.Sin(3*th)
	ex, ey := math.Cos(th)*r.rx*wave, math.Sin(th)*r.ry*wave
	return r.cx + ex*r.ca - ey*r.sa, r.cy + ex*r.sa + ey*r.ca, math.Sin(th)
}

func (r *ribbonLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	speed := float64(r.p.I("speed"))
	ln := r.p.F("length") * tau
	width, str := r.p.F("width"), r.p.F("strength")
	white := [3]float64{1, 1, 1}
	front := &Light{W: L.W, H: L.H, V: make([]float32, len(L.V)), Scale: 1}
	back := &Light{W: L.W, H: L.H, V: make([]float32, len(L.V)), Scale: 1}
	dirn := 1.0
	if speed < 0 {
		dirn = -1
	}
	for _, ph := range r.phases {
		head := tau * (speed*t + ph)
		const seg = 64
		var fr, bk []strokePt
		flush := func(dst *Light, pts []strokePt) {
			if len(pts) > 1 {
				layeredStroke(dst, pts, 0.3, 0.75)
			}
		}
		prevFront := true
		for s := 0; s <= seg; s++ {
			v := float64(s) / seg // 0 head .. 1 tail
			x, y, depth := r.at(head - dirn*ln*v)
			// scales: the body pulses along its length
			wd := width * (1 - 0.82*v) * (0.8 + 0.2*math.Sin(v*40-tau*t*4))
			col := lerp3(r.hd.V, r.color.V, smoothstep01(v*1.6))
			pt := strokePt{x, y, wd, str * (1 - 0.7*v), col}
			isFront := depth > 0
			if s > 0 && isFront != prevFront {
				// split where the body passes behind the artwork; share the
				// joint so the two parts meet
				if prevFront {
					fr = append(fr, pt)
					flush(front, fr)
					fr = nil
				} else {
					bk = append(bk, pt)
					flush(back, bk)
					bk = nil
				}
			}
			if isFront {
				fr = append(fr, pt)
			} else {
				bk = append(bk, pt)
			}
			prevFront = isFront
		}
		flush(front, fr)
		flush(back, bk)
		hx, hy, hd := r.at(head)
		dst := back
		if hd > 0 {
			dst = front
		}
		stampOriented(dst, hx, hy, 0, width*1.6, width*1.6, r.hd.V, str)
		stampOriented(dst, hx, hy, 0, width*0.6, width*0.6, white, str)
		// sparks shed behind the head, drifting outward
		for s := 0; s < 8; s++ {
			v := phase01(float64(s)/8 + t*speed*3)
			x, y, _ := r.at(head - dirn*ln*0.3*v)
			ox, oy := x-r.cx, y-r.cy
			d := math.Hypot(ox, oy) + 1e-6
			x += ox / d * v * 14
			y += oy / d * v * 14
			stampOriented(dst, x, y, 0, 1.2, 1.2, r.hd.V, str*(1-v))
		}
	}
	for k := 0; k < L.W*L.H; k++ {
		m := 1 - 0.85*float64(f.A[k])
		for ch := 0; ch < 3; ch++ {
			v := float64(front.V[3*k+ch]) + float64(back.V[3*k+ch])*m
			if v != 0 {
				L.add(k, ch, v)
			}
		}
	}
}

// ---- rainbow neon ----------------------------------------------------------------

type rainbowLayer struct {
	p      Params
	cx, cy float64
}

func (r *rainbowLayer) Prepare(c *Context, p Params, _ *RNG) error {
	r.p = p
	r.cx, r.cy = centerOf(c)
	return nil
}

func (r *rainbowLayer) Render(c *Context, f *Frame, i int, t float64, w *Working) {
	L := w.Light()
	d := c.FrameEdgeDist(i, f.A)
	width := r.p.F("width")
	gs := r.p.F("glow_size")
	glow := r.p.F("glow")
	bands := float64(r.p.I("bands"))
	speed := float64(r.p.I("speed"))
	sat := r.p.F("sat")
	str := r.p.F("strength")
	reach := width + 3*gs
	for k, dv := range d {
		dd := float64(dv)
		if dd < -1.5 || dd > reach {
			continue
		}
		var e float64
		if dd <= width {
			q := 0.0
			if dd < -0.5 {
				q = (-0.5 - dd) / 0.7
			}
			e = math.Exp(-q * q)
		} else {
			q := (dd - width) / 0.8
			e = math.Exp(-q * q)
		}
		if dd > 0 {
			q := dd / gs
			e += glow * math.Exp(-q*q) * 0.6
		}
		if e < 1e-3 {
			continue
		}
		x, y := float64(k%c.W), float64(k/c.W)
		hue := bands*math.Atan2(y-r.cy, (x-r.cx)*0.6)/tau + speed*t
		cr, cg, cb := hsv2rgb(phase01(hue), sat, 1)
		e *= str
		L.add(k, 0, e*cr)
		L.add(k, 1, e*cg)
		L.add(k, 2, e*cb)
	}
}
