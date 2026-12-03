package engine

import "math"

// Light is the additive light buffer of one frame, RGB interleaved.  It is
// float32 like the reference's L; every contribution computed in float64 is
// rounded to float32 as it is added.
type Light struct {
	W, H  int
	V     []float32
	Scale float32 // per-layer track envelope; zero means 1
	// Max makes add keep the brightest contribution instead of summing, for
	// scratch buffers of overlapping shapes (feathers) that must not burn
	// out to white where they overlap.
	Max bool
}

func (l *Light) add(k int, c int, v float64) {
	s := l.Scale
	if s == 0 {
		s = 1
	}
	if l.Max {
		l.V[3*k+c] = max(l.V[3*k+c], float32(v*float64(s)))
		return
	}
	l.V[3*k+c] = float32(float64(l.V[3*k+c]) + v*float64(s))
}

// Coord is a scalar position or length.  Strong marks a numpy float64 scalar
// (as opposed to a Python float); it decides whether pixel offsets are
// computed in float32 or float64, exactly as numpy 2 promotion does.
type Coord struct {
	V      float64
	Strong bool
}

// num is an array element as numpy would hold it: float32 unless f64.
type num struct {
	v   float64
	f64 bool
}

func n32(x float32) num { return num{v: float64(x)} }
func n64(x float64) num { return num{v: x, f64: true} }

func (a num) f32() float32 { return float32(a.v) }

func mul(a, b num) num {
	if a.f64 || b.f64 {
		return n64(a.v * b.v)
	}
	return n32(a.f32() * b.f32())
}

func add(a, b num) num {
	if a.f64 || b.f64 {
		return n64(a.v + b.v)
	}
	return n32(a.f32() + b.f32())
}

func sub(a, b num) num {
	if a.f64 || b.f64 {
		return n64(a.v - b.v)
	}
	return n32(a.f32() - b.f32())
}

// mulW / divW apply a Python float (weak: takes the array's precision).
func mulW(a num, k float64) num {
	if a.f64 {
		return n64(a.v * k)
	}
	return n32(a.f32() * float32(k))
}

func divW(a num, k float64) num {
	if a.f64 {
		return n64(a.v / k)
	}
	return n32(a.f32() / float32(k))
}

// divS divides by a scalar that is a numpy float64 when strong is set.
func divS(a num, k float64, strong bool) num {
	if strong {
		return n64(a.v / k)
	}
	return divW(a, k)
}

func neg(a num) num { a.v = -a.v; return a }

func absn(a num) num { a.v = math.Abs(a.v); return a }

func expn(a num) num {
	if a.f64 {
		return n64(Exp64(a.v))
	}
	return n32(Exp32(a.f32()))
}

// iadd is numpy's in-place `v += t`: the result keeps v's dtype.
func iadd(v, t num) num {
	s := add(v, t)
	if !v.f64 {
		return n32(float32(s.v))
	}
	return s
}

// stamp adds a soft star sprite (core + optional 4/8 rays) at (x, y), the
// port of postfx_title.stamp.  color is float64.
func stamp(L *Light, x, y Coord, color [3]float64, core float64, ray Coord, rayW, diag float64) {
	W, H := L.W, L.H
	r := int(math.Ceil(math.Max(math.Max(core*3, ray.V*1.2), 2)))
	ix, iy := int(x.V), int(y.V)
	x0, x1 := max(0, ix-r), min(W, ix+r+2)
	y0, y1 := max(0, iy-r), min(H, iy+r+2)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	cc := 2 * core * core
	var rayDen, diagDen float64
	if ray.V > 0 {
		q := ray.V / 2.2
		rayDen = 2 * (q * q)
		if diag > 0 {
			q = ray.V * diag / 2.2
			diagDen = 2 * (q * q)
		}
	}
	pos := func(i int, c Coord) num {
		if c.Strong {
			return n64(float64(i) - c.V)
		}
		return n32(float32(i) - float32(c.V))
	}
	// amp * exp(-|a|/ray_w) * exp(-(b*b)/den)
	rayTerm := func(amp float64, a, b num, den float64) num {
		t1 := mulW(expn(divW(neg(absn(a)), rayW)), amp)
		t2 := expn(divS(neg(mul(b, b)), den, ray.Strong))
		return mul(t1, t2)
	}
	for yy := y0; yy < y1; yy++ {
		dy := pos(yy, y)
		for xx := x0; xx < x1; xx++ {
			dx := pos(xx, x)
			v := expn(divW(neg(add(mul(dx, dx), mul(dy, dy))), cc))
			if ray.V > 0 {
				v = iadd(v, rayTerm(0.7, dy, dx, rayDen))
				v = iadd(v, rayTerm(0.7, dx, dy, rayDen))
				if diag > 0 {
					u := mulW(add(dx, dy), 0.7071)
					w := mulW(sub(dx, dy), 0.7071)
					v = iadd(v, rayTerm(0.35, w, u, diagDen))
					v = iadd(v, rayTerm(0.35, u, w, diagDen))
				}
			}
			k := yy*W + xx
			for c := 0; c < 3; c++ {
				L.add(k, c, v.v*color[c])
			}
		}
	}
}
