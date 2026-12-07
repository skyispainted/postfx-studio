package engine

import (
	"encoding/json"
	"math"
	"testing"
)

// synthetic title: an opaque, slightly moving blob with bright streaks
func synthSeq(W, H, N int) *Sequence {
	s := &Sequence{W: W, H: H, N: N}
	for i := 0; i < N; i++ {
		p := make([]uint8, 4*W*H)
		cx := float64(W)/2 + 3*math.Sin(2*math.Pi*float64(i)/float64(N))
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				dx, dy := (float64(x)-cx)/(float64(W)*0.3), (float64(y)-float64(H)/2)/(float64(H)*0.25)
				d := dx*dx + dy*dy
				k := 4 * (y*W + x)
				a := math.Max(0, math.Min(1, (1.2-d)*3))
				p[k] = uint8(120 + 100*math.Abs(math.Sin(float64(x)/7)))
				p[k+1] = uint8(60 + 50*math.Abs(math.Cos(float64(y)/5)))
				p[k+2] = 200
				p[k+3] = uint8(math.Round(a * 255))
			}
		}
		s.Pix = append(s.Pix, p)
	}
	return s
}

func allLayers(rng string) *Preset {
	p := &Preset{Name: "test", Seed: 42, RNG: rng}
	for _, t := range LayerTypes() {
		params := map[string]any{}
		for _, s := range t.Params {
			params[s.Key] = s.Default
		}
		p.Layers = append(p.Layers, LayerSpec{ID: t.Type, Type: t.Type, Params: params})
	}
	return p
}

func TestAlphaNeverLoweredAndBorderClear(t *testing.T) {
	s := synthSeq(120, 60, 24)
	pr := allLayers("layer")
	edge := 14.0
	pr.Edge = &edge // the border guarantee applies to the legacy 14 px fade
	r, err := NewRenderer(s, pr)
	if err != nil {
		t.Fatal(err)
	}
	W, H := s.W, s.H
	for i := 0; i < s.N; i++ {
		out := r.Frame(i)
		for k := 0; k < W*H; k++ {
			if out[4*k+3] < s.Pix[i][4*k+3] {
				t.Fatalf("frame %d px %d: alpha lowered", i, k)
			}
			x, y := k%W, k/W
			if (x == 0 || y == 0 || x == W-1 || y == H-1) && s.Pix[i][4*k+3] == 0 && out[4*k+3] != 0 {
				t.Fatalf("frame %d: light reaches the border at %d,%d", i, x, y)
			}
		}
	}
}

// Every layer must be periodic: the composite at t=1 equals t=0.
func TestLoopSeamless(t *testing.T) {
	// Iterate the registry so a newly registered effect cannot silently miss
	// the t=0 / t=1 seam check.
	for _, lt := range LayerTypes() {
		t.Run(lt.Type, func(t *testing.T) { testSeam(t, lt.Type) })
	}
}

func testSeam(t *testing.T, typ string) {
	s := synthSeq(120, 60, 24)
	p := &Preset{Name: "seam", Seed: 42, RNG: "layer"}
	for _, lt := range LayerTypes() {
		if lt.Type != typ {
			continue
		}
		params := map[string]any{}
		for _, sp := range lt.Params {
			params[sp.Key] = sp.Default
		}
		p.Layers = []LayerSpec{{ID: typ, Type: typ, Params: params}}
	}
	r, err := NewRenderer(s, p)
	if err != nil {
		t.Fatal(err)
	}
	f := s.Frame(0)
	frame := func(tt float64) []uint8 {
		base := &Surface{R: append([]float32{}, f.R...), G: append([]float32{}, f.G...),
			B: append([]float32{}, f.B...), A: append([]float32{}, f.A...), Lum: append([]float64{}, f.Lum...)}
		w := &Working{Base: base, W: s.W, H: s.H}
		for _, l := range r.layers {
			if l.recol != nil {
				l.recol.Apply(r.ctx, w.Base, tt)
				if w.L != nil {
					applyRecolorToLight(w.L, 1, func(ls *Surface) { l.recol.Apply(r.ctx, ls, tt) })
				}
			} else {
				l.layer.Render(r.ctx, f, 0, tt, w)
			}
		}
		out := make([]uint8, 4*s.W*s.H)
		for k := range base.A {
			var l0, l1, l2 float32
			if w.L != nil {
				l0, l1, l2 = w.L.V[3*k], w.L.V[3*k+1], w.L.V[3*k+2]
			}
			a := base.A[k]
			la := min(1, max(0, max(l0, l1, l2)))
			A := a + (1-a)*la
			for c, rgb := range []float32{base.R[k], base.G[k], base.B[k]} {
				ls := []float32{l0, l1, l2}[c]
				if A > 1e-4 {
					out[4*k+c] = to8((rgb*a + max(ls, 0)) / A)
				}
			}
			out[4*k+3] = to8(A)
		}
		return out
	}
	// the full stack must also never lower alpha
	for i := 0; i < s.N; i++ {
		out := r.Frame(i)
		for k := 0; k < s.W*s.H; k++ {
			if out[4*k+3] < s.Pix[i][4*k+3] {
				t.Fatalf("all-layers frame %d lowered alpha at %d", i, k)
			}
		}
	}
	a, b := frame(0), frame(1)
	for k := range a {
		if a[k] != b[k] {
			t.Fatalf("t=0 and t=1 differ at byte %d: %d vs %d", k, a[k], b[k])
		}
	}
}

// In "layer" mode a layer's randomness must not depend on its neighbours.
func TestLayerRNGIndependent(t *testing.T) {
	s := synthSeq(120, 60, 24)
	full := allLayers("layer")
	only := &Preset{Name: "m", Seed: 42, RNG: "layer"}
	for _, l := range full.Layers {
		if l.Type == "motes" {
			only.Layers = append(only.Layers, l)
		}
	}
	ra, _ := NewRenderer(s, full)
	rb, _ := NewRenderer(s, only)
	var ma, mb *moteLayer
	for _, l := range ra.layers {
		if m, ok := l.layer.(*moteLayer); ok {
			ma = m
		}
	}
	mb = rb.layers[0].layer.(*moteLayer)
	ja, _ := json.Marshal(len(ma.mo))
	if ma.mo[0] != mb.mo[0] {
		t.Fatalf("motes changed when other layers were added (%s)", ja)
	}
}

func TestBaseLayerOrdering(t *testing.T) {
	s := synthSeq(120, 60, 4)
	mk := func(baseFirst bool) *Preset {
		layers := []LayerSpec{
			{ID: "flash", Type: "flash", Params: map[string]any{"strength": 1, "phase": 0, "width": 1}},
			{ID: "base", Type: "base", Params: map[string]any{}},
		}
		if baseFirst {
			layers[0], layers[1] = layers[1], layers[0]
		}
		return &Preset{Name: "base-order", Seed: 1, RNG: "layer", Layers: layers}
	}
	a, err := NewRenderer(s, mk(true))
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewRenderer(s, mk(false))
	if err != nil {
		t.Fatal(err)
	}
	k := 4 * (30*120 + 60)
	under, over := a.Frame(0), b.Frame(0)
	if under[k] == over[k] && under[k+1] == over[k+1] && under[k+2] == over[k+2] {
		t.Fatalf("base order did not change the composite: %v %v", under[k:k+3], over[k:k+3])
	}
}

func TestBaseFrameRange(t *testing.T) {
	s := synthSeq(40, 20, 8)
	p := &Preset{Name: "range", Seed: 1, Layers: []LayerSpec{
		{ID: "base", Type: "base", Track: &Track{Start: 2, End: 5}, Params: map[string]any{}},
	}}
	if start, end := p.FrameRange(8); start != 2 || end != 5 {
		t.Fatalf("range = %d..%d, want 2..5", start, end)
	}
	if _, err := NewRenderer(s, p); err != nil {
		t.Fatal(err)
	}
	old := &Preset{Name: "old", Seed: 1}
	if start, end := old.FrameRange(8); start != 0 || end != 7 {
		t.Fatalf("old preset range = %d..%d", start, end)
	}
}

func TestBuiltinsValid(t *testing.T) {
	if n := len(Builtins()); n != 18 {
		t.Fatalf("%d built-ins", n)
	}
	if Builtin("4") == nil || Builtin("档位4") == nil {
		t.Fatal("alias lookup")
	}
}
