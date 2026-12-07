package engine

import "math"

// Surface is the mutable straight-alpha image a frame's layers work on.
// Light effects leave it alone and add into Light; recolour effects change
// these pixels (and, consistently, the light already added by earlier
// layers), so a grading layer at the top affects the whole stack.
type Surface struct {
	R, G, B, A []float32
	Lum        []float64
}

func (s *Surface) N() int { return len(s.A) }

func (s *Surface) Clone() *Surface {
	c := &Surface{R: make([]float32, len(s.R)), G: make([]float32, len(s.G)),
		B: make([]float32, len(s.B)), A: make([]float32, len(s.A)), Lum: make([]float64, len(s.Lum))}
	copy(c.R, s.R)
	copy(c.G, s.G)
	copy(c.B, s.B)
	copy(c.A, s.A)
	copy(c.Lum, s.Lum)
	return c
}

func (s *Surface) LuminanceAt(k int) float64 {
	return float64(s.R[k])*0.2126 + float64(s.G[k])*0.7152 + float64(s.B[k])*0.0722
}

// Working is what a layer sees for one frame.  Back and Front are the light
// accumulated below and above the artwork; L is the side the current layer
// should write to.
type Working struct {
	Base        *Surface
	Back, Front *Light
	L           *Light // nil until a light effect needs it
	W, H        int
	Scale       float64 // track envelope of the layer about to render
	front       bool
}

// SetSide switches between the light below the artwork (front=false) and the
// light above it (front=true).  The artwork layer itself is the boundary.
func (w *Working) SetSide(front bool) {
	if w.front != front {
		w.L = nil
	}
	w.front = front
}

func (w *Working) Light() *Light {
	if w.L == nil {
		w.L = &Light{W: w.W, H: w.H, V: make([]float32, 3*w.W*w.H)}
		if w.front {
			w.Front = w.L
		} else {
			w.Back = w.L
		}
	}
	if w.Scale == 0 {
		w.Scale = 1
	}
	w.L.Scale = float32(w.Scale)
	return w.L
}

// blendSurface mixes `after` (already applied in place) back toward `before`
// by env.  Straight-alpha colours are blended in premultiplied form.
func blendSurface(after, before *Surface, env float64) {
	for k := range after.A {
		a0, a1 := float64(before.A[k]), float64(after.A[k])
		a := a0 + (a1-a0)*env
		after.A[k] = float32(a)
		pairs := [][2]*float32{
			{&after.R[k], &before.R[k]}, {&after.G[k], &before.G[k]}, {&after.B[k], &before.B[k]},
		}
		for _, pair := range pairs {
			v0 := float64(*pair[1]) * a0
			v1 := float64(*pair[0]) * a1
			if a > 1e-6 {
				*pair[0] = float32((v0 + (v1-v0)*env) / a)
			}
		}
		after.Lum[k] = after.LuminanceAt(k)
	}
}

// Recolor is a layer that changes pixels instead of adding light.  Apply is
// called for the artwork and then for the light added so far.
type Recolor interface {
	RecolorPrepare(c *Context, p Params, rng *RNG) error
	Apply(c *Context, s *Surface, t float64)
}

// helpers shared by recolour layers ------------------------------------------

func clamp01(x float64) float64 { return max(0, min(1, x)) }

// rgb2hsv/hsv2rgb: h in [0,1), s and v in [0,1].
func rgb2hsv(r, g, b float64) (h, s, v float64) {
	mx, mn := max(r, g, b), min(r, g, b)
	v = mx
	d := mx - mn
	if d <= 1e-12 || mx <= 1e-12 {
		return 0, 0, v
	}
	s = d / mx
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, v
}

func hsv2rgb(h, s, v float64) (r, g, b float64) {
	h = h - math.Floor(h)
	h *= 6
	i := int(h)
	f := h - float64(i)
	p := v * (1 - s)
	q := v * (1 - s*f)
	tt := v * (1 - s*(1-f))
	switch i % 6 {
	case 0:
		return v, tt, p
	case 1:
		return q, v, p
	case 2:
		return p, v, tt
	case 3:
		return p, q, v
	case 4:
		return tt, p, v
	default:
		return v, p, q
	}
}

// grade applies hue/sat/value then a tint mix: the same order the hand-made
// colour sets used, so a grading layer can replace that script.
func grade(r, g, b float64, hue, sat, val float64, tint [3]float64, mix float64) (float64, float64, float64) {
	h, s, v := rgb2hsv(r, g, b)
	h += hue / 360
	s = clamp01(s * sat)
	v = clamp01(v * val)
	r, g, b = hsv2rgb(h, s, v)
	if mix > 0 {
		r += (tint[0] - r) * mix
		g += (tint[1] - g) * mix
		b += (tint[2] - b) * mix
	}
	return clamp01(r), clamp01(g), clamp01(b)
}

// smoothCurve is the v*(1-k)+smoothstep(v)*k contrast used on the colour sets.
func smoothCurve(v, k float64) float64 {
	s := v * v * (3 - 2*v)
	return v*(1-k) + s*k
}

// bilinear samples straight RGBA at fractional (x,y), clamped.
func bilinear(r, g, b, a []float32, w, h int, x, y float64) (float64, float64, float64, float64) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x > float64(w-1) {
		x = float64(w - 1)
	}
	if y > float64(h-1) {
		y = float64(h - 1)
	}
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, w-1), min(y0+1, h-1)
	fx, fy := x-float64(x0), y-float64(y0)
	at := func(c []float32) float64 {
		v00, v10 := float64(c[y0*w+x0]), float64(c[y0*w+x1])
		v01, v11 := float64(c[y1*w+x0]), float64(c[y1*w+x1])
		return (v00*(1-fx)+v10*fx)*(1-fy) + (v01*(1-fx)+v11*fx)*fy
	}
	return at(r), at(g), at(b), at(a)
}

// applyRecolorToLight runs a recolour effect over the light added so far, so
// grading above a light effect grades the glow too.  The light is treated as
// premultiplied colour with alpha = max channel.
func applyRecolorToLight(L *Light, env float64, fn func(*Surface)) {
	n := L.W * L.H
	s := &Surface{R: make([]float32, n), G: make([]float32, n), B: make([]float32, n),
		A: make([]float32, n), Lum: make([]float64, n)}
	for k := 0; k < n; k++ {
		a := max(L.V[3*k], L.V[3*k+1], L.V[3*k+2])
		s.A[k] = a
		if a > 1e-6 {
			s.R[k], s.G[k], s.B[k] = L.V[3*k]/a, L.V[3*k+1]/a, L.V[3*k+2]/a
		}
		s.Lum[k] = s.LuminanceAt(k)
	}
	var before *Surface
	if env < 1 {
		before = s.Clone()
	}
	fn(s)
	if before != nil {
		blendSurface(s, before, env)
	}
	for k := 0; k < n; k++ {
		copy(L.V[3*k:3*k+3], []float32{s.R[k] * s.A[k], s.G[k] * s.A[k], s.B[k] * s.A[k]})
	}
}
