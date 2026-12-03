package engine

import (
	"fmt"
	"math"
)

// ResizeRGBA scales straight-alpha RGBA.  Downscaling averages the exact
// source area under each output pixel (no ringing, the right filter for
// shrinking video frames); upscaling is bilinear.  Colour is averaged
// premultiplied, so transparent pixels do not bleed their colour.
func ResizeRGBA(src []uint8, w, h, nw, nh int) ([]uint8, error) {
	if w <= 0 || h <= 0 || nw <= 0 || nh <= 0 || len(src) < 4*w*h {
		return nil, fmt.Errorf("尺寸无效 %dx%d -> %dx%d", w, h, nw, nh)
	}
	if w == nw && h == nh {
		return append([]uint8(nil), src[:4*w*h]...), nil
	}
	// premultiplied float planes
	pre := make([]float32, 4*w*h)
	for k := 0; k < w*h; k++ {
		a := float32(src[4*k+3]) / 255
		pre[4*k] = float32(src[4*k]) * a
		pre[4*k+1] = float32(src[4*k+1]) * a
		pre[4*k+2] = float32(src[4*k+2]) * a
		pre[4*k+3] = a
	}
	tmp := make([]float32, 4*nw*h)
	wx := weights(w, nw)
	for y := 0; y < h; y++ {
		for x := 0; x < nw; x++ {
			var acc [4]float32
			for _, t := range wx[x] {
				s := 4 * (y*w + t.i)
				for c := 0; c < 4; c++ {
					acc[c] += pre[s+c] * t.w
				}
			}
			copy(tmp[4*(y*nw+x):], acc[:])
		}
	}
	out := make([]uint8, 4*nw*nh)
	wy := weights(h, nh)
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			var acc [4]float32
			for _, t := range wy[y] {
				s := 4 * (t.i*nw + x)
				for c := 0; c < 4; c++ {
					acc[c] += tmp[s+c] * t.w
				}
			}
			k := 4 * (y*nw + x)
			a := acc[3]
			if a > 1e-6 {
				out[k] = u8(acc[0] / a)
				out[k+1] = u8(acc[1] / a)
				out[k+2] = u8(acc[2] / a)
			}
			out[k+3] = u8(a * 255)
		}
	}
	return out, nil
}

func u8(v float32) uint8 {
	return uint8(math.Round(float64(max(0, min(255, v)))))
}

type tap struct {
	i int
	w float32
}

// weights returns, per output index, the source taps along one axis.
func weights(n, nn int) [][]tap {
	out := make([][]tap, nn)
	s := float64(n) / float64(nn)
	for o := 0; o < nn; o++ {
		if s >= 1 { // area average over [o*s, (o+1)*s)
			x0, x1 := float64(o)*s, float64(o+1)*s
			for i := int(x0); i < n && float64(i) < x1; i++ {
				cov := math.Min(x1, float64(i+1)) - math.Max(x0, float64(i))
				if cov > 0 {
					out[o] = append(out[o], tap{i, float32(cov / s)})
				}
			}
			continue
		}
		// bilinear, pixel centres aligned
		x := (float64(o)+0.5)*s - 0.5
		i0 := int(math.Floor(x))
		f := x - float64(i0)
		a, b := max(0, min(n-1, i0)), max(0, min(n-1, i0+1))
		out[o] = append(out[o], tap{a, float32(1 - f)}, tap{b, float32(f)})
	}
	return out
}
