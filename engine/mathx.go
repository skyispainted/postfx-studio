package engine

import (
	"math"
	"sync"
)

// Numerics that must agree bit for bit with numpy/scipy (see rng.go for why),
// and with themselves on every GOARCH: nothing here may call into
// architecture-specific assembly in package math.

// fma32 is a correctly rounded float32 fused multiply-add (a*b + c), as the
// _mm256_fmadd_ps used by numpy's AVX2 exp.
func fma32(a, b, c float32) float32 {
	p := float64(a) * float64(b) // exact: 24+24 bits
	cc := float64(c)
	s := p + cc
	// two-sum error
	bb := s - p
	e := (p - (s - bb)) + (cc - bb)
	if e != 0 {
		// round to odd, then the narrowing below rounds correctly
		u := math.Float64bits(s)
		if u&1 == 0 {
			if (e > 0) == (s > 0) {
				u++
			} else {
				u--
			}
			s = math.Float64frombits(u)
		}
	}
	return float32(s)
}

const (
	expXMax  = float32(88.72283935546875)
	expXMin  = float32(-103.97208404541015625)
	expLog2e = float32(1.442695040888963407359924681001892137)
	expMagic = float32(0x1.800000p+23)
	expC1    = float32(-6.93145752e-1)
	expC2    = float32(-1.42860677e-6)
	expP0    = float32(9.999999999980870924916e-01)
	expP1    = float32(7.257664613233124478488e-01)
	expP2    = float32(2.473615434895520810817e-01)
	expP3    = float32(5.114512081637298353406e-02)
	expP4    = float32(6.757896990527504603057e-03)
	expP5    = float32(5.082762527590693718096e-04)
	expQ0    = float32(1.0)
	expQ1    = float32(-2.742335390411667452936e-01)
	expQ2    = float32(2.159509375685829852307e-02)
	expMinQd = float32(-125)
)

// Exp32 reproduces numpy's float32 exp (AVX2+FMA3 kernel, the one numpy uses
// on Windows/x86-64): Cody-Waite reduction and a 5/2 rational approximation.
func Exp32(x float32) float32 {
	if x != x {
		return x
	}
	if x >= expXMax {
		return float32(math.Inf(1))
	}
	if x <= expXMin {
		return 0
	}
	// MSVC contracts the mul+add of the rounding trick into one FMA
	q := fma32(x, expLog2e, expMagic) - expMagic
	r := fma32(q, expC1, x)
	r = fma32(q, expC2, r)
	r = fma32(q, 0, r)
	num := fma32(expP5, r, expP4)
	num = fma32(num, r, expP3)
	num = fma32(num, r, expP2)
	num = fma32(num, r, expP1)
	num = fma32(num, r, expP0)
	den := fma32(expQ2, r, expQ1)
	den = fma32(den, r, expQ0)
	poly := num / den
	if q <= expMinQd {
		diff := -(q - expMinQd)
		two := float32(int32(1) << uint(int32(diff)))
		p := addExp(poly, int32(expMinQd))
		return p / two
	}
	return addExp(poly, int32(q))
}

// addExp adds k to the biased exponent field (_mm256_add_epi32 on the bits).
func addExp(f float32, k int32) float32 {
	return math.Float32frombits(uint32(int32(math.Float32bits(f)) + k<<23))
}

// Exp64 is Go's portable exp (FreeBSD e_exp.c), used on every GOARCH so that
// the native CLI and the wasm build agree exactly.
func Exp64(x float64) float64 {
	const (
		Ln2Hi     = 6.93147180369123816490e-01
		Ln2Lo     = 1.90821492927058770002e-10
		Log2e     = 1.44269504088896338700e+00
		Overflow  = 7.09782712893383973096e+02
		Underflow = -7.45133219101941108420e+02
		NearZero  = 1.0 / (1 << 28)
	)
	switch {
	case x != x || math.IsInf(x, 1):
		return x
	case math.IsInf(x, -1):
		return 0
	case x > Overflow:
		return math.Inf(1)
	case x < Underflow:
		return 0
	case -NearZero < x && x < NearZero:
		return 1 + x
	}
	var k int
	switch {
	case x < 0:
		k = int(Log2e*x - 0.5)
	case x > 0:
		k = int(Log2e*x + 0.5)
	}
	hi := x - float64(k)*Ln2Hi
	lo := float64(k) * Ln2Lo
	return expmulti(hi, lo, k)
}

func expmulti(hi, lo float64, k int) float64 {
	const (
		P1 = 1.66666666666666657415e-01
		P2 = -2.77777777770155933842e-03
		P3 = 6.61375632143793436117e-05
		P4 = -1.65339022054652515390e-06
		P5 = 4.13813679705723846039e-08
	)
	r := hi - lo
	t := r * r
	c := r - t*(P1+t*(P2+t*(P3+t*(P4+t*P5))))
	y := 1 - ((lo - (r*c)/(2-c)) - hi)
	return math.Ldexp(y, k)
}

// pairwiseSum64 is numpy's pairwise summation of a contiguous float64 run.
func pairwiseSum64(a []float64) float64 {
	n := len(a)
	if n < 8 {
		res := 0.0
		for _, v := range a {
			res += v
		}
		return res
	}
	if n <= 128 {
		var r [8]float64
		copy(r[:], a[:8])
		i := 8
		for ; i < n-n%8; i += 8 {
			for j := 0; j < 8; j++ {
				r[j] += a[i+j]
			}
		}
		res := ((r[0] + r[1]) + (r[2] + r[3])) + ((r[4] + r[5]) + (r[6] + r[7]))
		for ; i < n; i++ {
			res += a[i]
		}
		return res
	}
	n2 := n / 2
	n2 -= n2 % 8
	return pairwiseSum64(a[:n2]) + pairwiseSum64(a[n2:])
}

// pairwiseSum32 is the float32 flavour (float32 accumulators).
func pairwiseSum32(a []float32) float32 {
	n := len(a)
	if n < 8 {
		var res float32
		for _, v := range a {
			res += v
		}
		return res
	}
	if n <= 128 {
		var r [8]float32
		copy(r[:], a[:8])
		i := 8
		for ; i < n-n%8; i += 8 {
			for j := 0; j < 8; j++ {
				r[j] += a[i+j]
			}
		}
		res := ((r[0] + r[1]) + (r[2] + r[3])) + ((r[4] + r[5]) + (r[6] + r[7]))
		for ; i < n; i++ {
			res += a[i]
		}
		return res
	}
	n2 := n / 2
	n2 -= n2 % 8
	return pairwiseSum32(a[:n2]) + pairwiseSum32(a[n2:])
}

// gaussKernel == scipy.ndimage._gaussian_kernel1d(sigma, 0, int(4*sigma+0.5)).
func gaussKernel(sigma float64) []float64 {
	radius := int(4.0*sigma + 0.5)
	k := make([]float64, 2*radius+1)
	c := -0.5 / (sigma * sigma)
	for i := range k {
		x := i - radius
		k[i] = Exp64(c * float64(x*x))
	}
	s := pairwiseSum64(k)
	for i := range k {
		k[i] /= s
	}
	return k
}

var kernelCache sync.Map // float64 -> []float64

func kernel(sigma float64) []float64 {
	if k, ok := kernelCache.Load(sigma); ok {
		return k.([]float64)
	}
	k := gaussKernel(sigma)
	kernelCache.Store(sigma, k)
	return k
}

// correlateLine is scipy's symmetric NI_Correlate1D on one line with
// mode='reflect'.  buf must hold len(line)+2*r doubles.
func correlateLine(line []float64, out []float64, w []float64, buf []float64) {
	r := len(w) / 2
	n := len(line)
	ext := buf[:n+2*r]
	for i := 0; i < n+2*r; i++ {
		ext[i] = line[mirror(i-r, n)]
	}
	fw := w[r:]
	for l := 0; l < n; l++ {
		c := l + r
		v := ext[c] * fw[0]
		for j := -r; j < 0; j++ {
			v += (ext[c+j] + ext[c-j]) * w[r+j]
		}
		out[l] = v
	}
}

// mirror maps an index onto [0,n) as 'd c b a | a b c d | d c b a'.
func mirror(i, n int) int {
	if n == 1 {
		return 0
	}
	p := 2 * n
	i %= p
	if i < 0 {
		i += p
	}
	if i >= n {
		i = p - 1 - i
	}
	return i
}

// Gauss64 == scipy.ndimage.gaussian_filter(float64 image, sigma).
func Gauss64(src []float64, H, W int, sigma float64) []float64 {
	w := kernel(sigma)
	r := len(w) / 2
	mx := H
	if W > mx {
		mx = W
	}
	buf := make([]float64, mx+2*r)
	line := make([]float64, mx)
	out := make([]float64, mx)
	tmp := make([]float64, H*W)
	for x := 0; x < W; x++ { // axis 0
		for y := 0; y < H; y++ {
			line[y] = src[y*W+x]
		}
		correlateLine(line[:H], out[:H], w, buf)
		for y := 0; y < H; y++ {
			tmp[y*W+x] = out[y]
		}
	}
	res := make([]float64, H*W)
	for y := 0; y < H; y++ { // axis 1
		correlateLine(tmp[y*W:(y+1)*W], res[y*W:(y+1)*W], w, buf)
	}
	return res
}

// Gauss32 == scipy.ndimage.gaussian_filter(float32 image, sigma): double
// arithmetic per line, stored back as float32 after each axis.
func Gauss32(src []float32, H, W int, sigma float64) []float32 {
	w := kernel(sigma)
	r := len(w) / 2
	mx := H
	if W > mx {
		mx = W
	}
	buf := make([]float64, mx+2*r)
	line := make([]float64, mx)
	out := make([]float64, mx)
	tmp := make([]float32, H*W)
	for x := 0; x < W; x++ {
		for y := 0; y < H; y++ {
			line[y] = float64(src[y*W+x])
		}
		correlateLine(line[:H], out[:H], w, buf)
		for y := 0; y < H; y++ {
			tmp[y*W+x] = float32(out[y])
		}
	}
	res := make([]float32, H*W)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			line[x] = float64(tmp[y*W+x])
		}
		correlateLine(line[:W], out[:W], w, buf)
		for x := 0; x < W; x++ {
			res[y*W+x] = float32(out[x])
		}
	}
	return res
}
