package engine

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"
)

// These tests compare against dumps made by numpy/scipy (see tools/); they are
// skipped when PFX_REF is not set.

func readF32(t *testing.T, p string) []float32 {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v
}

func readF64(t *testing.T, p string) []float64 {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	v := make([]float64, len(b)/8)
	for i := range v {
		v[i] = math.Float64frombits(binary.LittleEndian.Uint64(b[8*i:]))
	}
	return v
}

func refDir(t *testing.T) string {
	d := os.Getenv("PFX_REF")
	if d == "" {
		t.Skip("PFX_REF not set")
	}
	return d
}

func TestExp32Numpy(t *testing.T) {
	d := refDir(t)
	in, out := readF32(t, d+"/exp_in.bin"), readF32(t, d+"/exp_out.bin")
	bad := 0
	for i, x := range in {
		if g := Exp32(x); math.Float32bits(g) != math.Float32bits(out[i]) {
			if bad < 5 {
				t.Logf("x=%g go=%g np=%g", x, g, out[i])
			}
			bad++
		}
	}
	if bad > 0 {
		t.Fatalf("%d/%d mismatches", bad, len(in))
	}
}

func TestGaussNumpy(t *testing.T) {
	d := refDir(t)
	img := readF32(t, d+"/g_in32.bin")
	H, W := 148, 263
	img64 := make([]float64, len(img))
	for i, v := range img {
		img64[i] = float64(v) * 1.3
	}
	for _, s := range []float64{0.6, 1.0, 3.0, 3.5, 10.0} {
		r32 := readF32(t, fmt.Sprintf("%s/g32_%v.bin", d, s))
		r64 := readF64(t, fmt.Sprintf("%s/g64_%v.bin", d, s))
		g32, g64 := Gauss32(img, H, W, s), Gauss64(img64, H, W, s)
		b32, b64 := 0, 0
		for i := range g32 {
			if g32[i] != r32[i] {
				b32++
			}
			if g64[i] != r64[i] {
				b64++
			}
		}
		t.Logf("sigma %v: f32 mismatches %d, f64 mismatches %d", s, b32, b64)
		if b32 > 0 || b64 > 0 {
			t.Fail()
		}
	}
}
