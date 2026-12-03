package engine

import "math"

// Fire and explosion layers.  These are pure post effects: no text, no new
// objects, just light shaped like flame and blast.

func init() {
	register(&LayerType{
		Type: "fireball", Label: "爆燃火球", Group: "燃向",
		Help: "周期炸出翻滚的火球：白热核心、橙红火团、飞散火星和一圈热气",
		Params: []ParamSpec{
			{Key: "count", Label: "每圈几次", Type: "int", Min: 1, Max: 4, Step: 1, Default: 1},
			{Key: "phase", Label: "出现时机", Type: "float", Min: 0, Max: 1, Step: 0.01, Default: 0},
			{Key: "size", Label: "火球大小", Type: "float", Min: 0.3, Max: 2.5, Step: 0.01, Default: 0.9, Help: "相对主体半径"},
			{Key: "grow", Label: "膨胀", Type: "float", Min: 0.5, Max: 3, Step: 0.01, Default: 1.6},
			{Key: "turbulence", Label: "翻滚", Type: "float", Min: 0, Max: 1.5, Step: 0.01, Default: 0.9},
			{Key: "embers", Label: "火星", Type: "int", Min: 0, Max: 60, Step: 1, Default: 24},
			{Key: "strength", Label: "强度", Type: "float", Min: 0, Max: 3, Step: 0.01, Default: 1.4},
			{Key: "color", Label: "外焰", Type: "color", Default: "#ff2a06"},
			{Key: "mid", Label: "中焰", Type: "color", Default: "#ff8a10"},
			{Key: "core", Label: "焰心", Type: "color", Default: "#fff8d0"},
		},
		New: func() Layer { return &fireballLayer{} },
	})
}

// fireRamp maps 0..1 flame intensity through outer → mid → core.  Additive
// light would otherwise turn every hot pixel white.
func fireRamp(v float64, outer, mid, core [3]float64, out *[3]float64) {
	hot := smoothstep01((v - 0.62) / 0.38)
	warm := smoothstep01(v / 0.62)
	for ch := 0; ch < 3; ch++ {
		col := outer[ch] + (mid[ch]-outer[ch])*warm
		out[ch] = col + (core[ch]-col)*hot
	}
}

// ---- fireball ------------------------------------------------------------------

type fireballLayer struct {
	p                Params
	color, mid, core Color
	seed             int
}

func (f *fireballLayer) Prepare(c *Context, p Params, rng *RNG) error {
	f.p = p
	f.color, f.mid, f.core = c.Color(p.S("color")), c.Color(p.S("mid")), c.Color(p.S("core"))
	f.seed = int(rng.Uint32() & 0xffff)
	return nil
}

// Render bursts outward from the live silhouette.  At the start the fire
// hugs the edge; then the burning band expands away from the artwork and
// fades.  Nothing is drawn as a free-floating circle in the background.
func (f *fireballLayer) Render(c *Context, frame *Frame, i int, t float64, w *Working) {
	L := w.Light()
	n := f.p.I("count")
	cyc := t*float64(n) - f.p.F("phase")*float64(n)
	burst := int(math.Floor(cyc))
	u := cyc - math.Floor(cyc)
	const life = 0.6
	if u >= life {
		return
	}
	x := u / life
	d := c.FrameEdgeDist(i, frame.A)
	// the front races away from the silhouette and thins as it goes
	reach := math.Max(6, math.Hypot(float64(c.W), float64(c.H))*0.075*f.p.F("size"))
	front := reach * (0.12 + 0.88*math.Pow(x, 0.7)) * (1 + 0.15*f.p.F("grow"))
	thick := reach*(0.16-0.08*x) + 2.5
	env := math.Pow(1-x, 0.7) * smoothstep01(x/0.04)
	turb := f.p.F("turbulence")
	str := f.p.F("strength")
	sc := math.Max(2, reach*0.22)
	seed := f.seed + burst*977
	const py = 8
	off := float64(n) * t * py
	var col [3]float64
	// burning band outside the silhouette
	for k, dv := range d {
		if dv < -2.5 {
			continue
		}
		dd := float64(dv)
		px, pyx := float64(k%c.W), float64(k/c.W)
		nx, ny := px/sc, pyx/(sc*1.35)
		warp := 0.6 * (periodicNoise(nx*0.5+1.7, ny*0.5+off*0.5, py/2, seed+1) - 0.5)
		nz := 0.6*periodicNoise(nx+warp, ny+off, py, seed) +
			0.4*periodicNoise(2*nx+warp, 2*ny+2*off, 2*py, seed+2)
		// Each pixel's front is pushed out by the noise, so the blast leaves
		// ragged tongues instead of a clean rectangular contour.
		frontPx := front + (nz-0.45)*thick*2.6
		q := (dd - frontPx) / thick
		band := math.Exp(-q * q)
		if band < 0.01 {
			continue
		}
		v := band * (0.5 + nz) * 1.3
		v *= 1 - 0.3*turb
		v = clamp01(v)
		if v < 0.01 {
			continue
		}
		fireRamp(v, f.color.V, f.mid.V, f.core.V, &col)
		e := env * str * v * (1 - 0.18*x)
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*col[ch])
		}
	}
	// the artwork edge itself keeps a white-hot rim while it burns
	for k, a := range frame.A {
		if a < 0.2 {
			continue
		}
		dd := float64(d[k])
		if dd < -4 || dd > 3 {
			continue
		}
		q := dd / 3.2
		e := env * str * 0.8 * math.Exp(-q*q) * float64(a)
		if e < 1e-3 {
			continue
		}
		for ch := 0; ch < 3; ch++ {
			L.add(k, ch, e*f.core.V[ch])
		}
	}
	// sparks thrown out of the burning silhouette
	ne := f.p.I("embers")
	for j := 0; j < ne; j++ {
		h := uint32(j*2654435761) ^ uint32(seed)
		h = (h ^ (h >> 13)) * 1274126177
		// find an edge pixel with the requested deterministic hash
		want := int(h % uint32(len(d)))
		best := -1
		for offk := 0; offk < len(d); offk++ {
			k := (want + offk) % len(d)
			if frame.A[k] > 0.3 && math.Abs(float64(d[k])) < 2.5 {
				best = k
				break
			}
		}
		if best < 0 {
			continue
		}
		px, pyx := float64(best%c.W), float64(best/c.W)
		cx, cy := centerOf(c)
		ox, oy := px-cx, pyx-cy
		ln := math.Hypot(ox, oy) + 1e-6
		dist := reach * (0.5 + 1.3*math.Pow(x, 0.7)) * (0.6 + 0.7*float64((h>>16)&0xff)/255)
		ex := px + ox/ln*dist
		ey := pyx + oy/ln*dist - reach*0.15*x
		g := env * str * (0.65 + 0.35*math.Cos(tau*x*4))
		stampOriented(L, ex, ey, math.Atan2(oy, ox), 1.6, 0.55, f.core.V, g*0.6)
	}
}

// keep the compiler/reader honest: firefield was removed on purpose (a
// full-screen background inferno is not "coming out of the artwork").
