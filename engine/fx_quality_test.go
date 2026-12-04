package engine

import (
	"math"
	"testing"
)

// softTitle is a glowing title-like alpha: a solid oval surrounded by a wide
// soft glow, with frame-to-frame noise in the alpha.
func softTitle(W, H, N int) *Sequence {
	s := &Sequence{W: W, H: H, N: N}
	rng := uint32(7)
	next := func() float64 {
		rng = rng*1664525 + 1013904223
		return float64(rng>>8) / float64(1<<24)
	}
	for i := 0; i < N; i++ {
		p := make([]uint8, 4*W*H)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				dx := (float64(x) - float64(W)/2) / (float64(W) * 0.28)
				dy := (float64(y) - float64(H)/2) / (float64(H) * 0.25)
				d := math.Sqrt(dx*dx + dy*dy)
				a := 0.0
				if d < 1 {
					a = 0.72 + 0.25*next()
				} else {
					a = 0.55 * math.Exp(-(d-1)*5) * (0.75 + 0.5*next())
				}
				k := 4 * (y*W + x)
				p[k], p[k+1], p[k+2], p[k+3] = 220, 170, 90, uint8(math.Round(255*clamp01(a)))
			}
		}
		s.Pix = append(s.Pix, p)
	}
	return s
}

func renderLayerAt(t *testing.T, s *Sequence, typ string, params map[string]any, i int) []uint8 {
	t.Helper()
	r, err := NewRenderer(s, &Preset{Name: typ, Seed: 1, RNG: "layer",
		Layers: []LayerSpec{{ID: typ, Type: typ, Params: params}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Frame(i)
}

func TestOutlineIgnoresInteriorNoise(t *testing.T) {
	W, H := 120, 70
	s := softTitle(W, H, 4)
	out := renderLayerAt(t, s, "outline", map[string]any{"width": 2, "strength": 1.2, "pulse": 0}, 0)
	src := s.Pix[0]
	var deep, edge float64
	var nd, ne int
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			dx := (float64(x) - float64(W)/2) / (float64(W) * 0.28)
			dy := (float64(y) - float64(H)/2) / (float64(H) * 0.25)
			d := math.Sqrt(dx*dx + dy*dy)
			k := 4 * (y*W + x)
			diff := math.Abs(float64(out[k]) - float64(src[k]))
			if d < 0.55 {
				deep += diff
				nd++
			}
			if d > 0.98 && d < 1.12 {
				edge += float64(out[k+3]) - float64(src[k+3])
				ne++
			}
		}
	}
	if deep/float64(nd) > 0.5 {
		t.Fatalf("outline lights the noisy interior: mean diff %.2f", deep/float64(nd))
	}
	if edge/float64(ne) < 25 {
		t.Fatalf("outline is too weak at the edge: mean alpha gain %.2f", edge/float64(ne))
	}
}

// Edge effects must follow the live frame.  The subject sits on the left in
// half of the loop and on the right in the other half; when the subject is on
// the left, nothing may be drawn on the right (the loop-mean silhouette there
// would show as a static ghost).
func TestEdgeEffectsHaveNoGhost(t *testing.T) {
	W, H, N := 160, 60, 8
	s := &Sequence{W: W, H: H, N: N}
	for i := 0; i < N; i++ {
		cx := 40.0
		if i >= N/2 {
			cx = 120
		}
		p := make([]uint8, 4*W*H)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				dx, dy := (float64(x)-cx)/16, (float64(y)-30)/12
				if dx*dx+dy*dy < 1 {
					k := 4 * (y*W + x)
					p[k], p[k+1], p[k+2], p[k+3] = 200, 160, 80, 255
				}
			}
		}
		s.Pix = append(s.Pix, p)
	}
	for _, typ := range []string{"outline", "chase", "fireaura", "gild", "heat"} {
		params := map[string]any{}
		for _, sp := range layerType(typ).Params {
			params[sp.Key] = sp.Default
		}
		out := renderLayerAt(t, s, typ, params, 0)
		worst := 0
		for y := 0; y < H; y++ {
			for x := 100; x < 140; x++ {
				k := 4 * (y*W + x)
				worst = max(worst, int(out[k+3]))
			}
		}
		if worst > 3 {
			t.Errorf("%s: ghost of the other frames' silhouette, alpha %d", typ, worst)
		}
	}
}

func TestRingIsNotCroppedToRectangle(t *testing.T) {
	W, H := 240, 120
	s := synthSeq(W, H, 4)
	params := map[string]any{"radius": 80, "width": 10, "aspect": 1.8, "strength": 1}
	out := renderLayerAt(t, s, "ring", params, 2)
	// At phase 0.5 the ring radius is 40, so its right side is near x=192.
	// The old bounds used outer/aspect horizontally and stopped near x=148.
	k := 4 * ((H/2)*W + 190)
	if out[k+3] < 40 {
		t.Fatalf("right side of the ellipse is missing: alpha %d", out[k+3])
	}
}

// Directional fire aura: angle 0 is the right edge, so the left edge stays
// clear; the transition is a smooth angular weight, not a hard cut.
func TestFireauraDirection(t *testing.T) {
	W, H := 160, 80
	s := softTitle(W, H, 4)
	params := map[string]any{
		"angle": 0, "arc": 80, "height": 20, "spread": 10,
		"turbulence": 0, "inner": 0, "strength": 1,
	}
	out := renderLayerAt(t, s, "fireaura", params, 0)
	src := s.Pix[0]
	left, right := 0, 0
	for y := 28; y < 52; y++ {
		for x := 20; x < 34; x++ {
			k := 4 * (y*W + x)
			left += max(0, int(out[k+3])-int(src[k+3]))
		}
		for x := 126; x < 142; x++ {
			k := 4 * (y*W + x)
			right += max(0, int(out[k+3])-int(src[k+3]))
		}
	}
	if right < left*3 {
		t.Fatalf("direction not applied: left=%d right=%d", left, right)
	}
}
