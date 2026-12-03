package engine

import "math"

// stampOriented is the compact sprite the newer particle layers use: a soft
// core plus a faint streak along `angle` (an ellipse, optionally a grain).
// Unlike stamp() it is not constrained by the legacy float32/float64 rules.
func stampOriented(L *Light, x, y, angle, along, across float64, color [3]float64, gain float64) {
	H, W := L.H, L.W
	r := int(math.Ceil(math.Max(along*2.5, across*3))) + 1
	ix, iy := int(x), int(y)
	x0, x1 := max(0, ix-r), min(W, ix+r+2)
	y0, y1 := max(0, iy-r), min(H, iy+r+2)
	if x0 >= x1 || y0 >= y1 {
		return
	}
	ca, sa := math.Cos(angle), math.Sin(angle)
	a2 := 2 * along * along
	c2 := 2 * across * across
	rr := float64(r)
	for yy := y0; yy < y1; yy++ {
		dy := float64(yy) - y
		for xx := x0; xx < x1; xx++ {
			dx := float64(xx) - x
			d2 := dx*dx + dy*dy
			if d2 > rr*rr {
				continue
			}
			u := dx*ca + dy*sa
			v := -dx*sa + dy*ca
			e := math.Exp(-(u*u)/a2-(v*v)/c2) + 0.35*math.Exp(-(u*u)/(4*a2*4)-(v*v)/(c2*0.16))
			// The streak term is still bright at the stamp radius; fade
			// the outer 40% so big stamps do not show a hard circular edge.
			e *= smoothstep01((rr - math.Sqrt(d2)) / (0.4 * rr))
			v2 := e * gain
			k := yy*W + xx
			for ch := 0; ch < 3; ch++ {
				L.add(k, ch, v2*color[ch])
			}
		}
	}
}

// outlineMask is a hollow band at the silhouette edge: f(alpha) - f(alpha
// eroded by `width`), where f is a soft step that avoids hard stair steps.
func outlineMask(stable []float32, W, H, width int, soft float64) []float32 {
	n := W * H
	if width < 1 {
		width = 1
	}
	er := stable
	if width > 1 {
		// separable min filter (erode): rows, then columns
		tmp := make([]float32, n)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				v := float32(1)
				for xx := max(0, x-width); xx <= min(W-1, x+width); xx++ {
					v = min(v, stable[y*W+xx])
				}
				tmp[y*W+x] = v
			}
		}
		dst := make([]float32, n)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				v := float32(1)
				for yy := max(0, y-width); yy <= min(H-1, y+width); yy++ {
					v = min(v, tmp[yy*W+x])
				}
				dst[y*W+x] = v
			}
		}
		er = dst
	}
	out := make([]float32, n)
	soft = max(0.05, soft)
	for k := 0; k < n; k++ {
		a := float64(stable[k])
		b := float64(er[k])
		out[k] = float32(clamp01((a-b)/soft) * a)
	}
	return out
}

// silhouette is the stable alpha as a float64 mask, edges smoothed a little.
func silhouette(stable []float32) []float64 {
	out := make([]float64, len(stable))
	for k, v := range stable {
		out[k] = float64(v)
	}
	return out
}

// brightestStable returns (x, y) of the brightest stable point; it is the
// anchor for lens ghosts and the like.
func brightestStable(c *Context) (float64, float64) {
	best := 0
	score := 0.0
	for k, a := range c.Stable {
		s := float64(a) * c.LumMean[k]
		if s > score {
			best, score = k, s
		}
	}
	return float64(best % c.W), float64(best / c.W)
}
