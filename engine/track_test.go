package engine

import "testing"

func TestTrackEnvelope(t *testing.T) {
	N := 24
	l := LayerSpec{Track: &Track{Start: 6, End: 17, FadeIn: 4, FadeOut: 4}}
	for _, i := range []int{0, 5, 18, 23} {
		if e := l.trackEnv(i, N); e != 0 {
			t.Errorf("outside frame %d env %g", i, e)
		}
	}
	if e := l.trackEnv(6, N); e != 0 {
		t.Errorf("fade-in start %g", e)
	}
	if e := l.trackEnv(10, N); e != 1 {
		t.Errorf("fade-in end %g", e)
	}
	if e := l.trackEnv(13, N); e != 1 {
		t.Errorf("fade-out start %g", e)
	}
	if e := l.trackEnv(17, N); e != 0 {
		t.Errorf("fade-out end %g", e)
	}
}

func TestTrackWrap(t *testing.T) {
	N := 24
	l := LayerSpec{Track: &Track{Start: 20, End: 3}}
	for _, i := range []int{20, 23, 0, 3} {
		if e := l.trackEnv(i, N); e != 1 {
			t.Errorf("wrapped active frame %d env %g", i, e)
		}
	}
	for _, i := range []int{4, 10, 19} {
		if e := l.trackEnv(i, N); e != 0 {
			t.Errorf("gap frame %d env %g", i, e)
		}
	}
	// the loop endpoint is the same point
	if a, b := l.trackEnv(0, N), l.trackEnv(N, N); a != b {
		t.Errorf("seam env %g vs %g", a, b)
	}
}

func TestTrackFadeRenderer(t *testing.T) {
	s := synthSeq(40, 24, 12)
	pr := &Preset{Name: "track", Seed: 7, RNG: "layer", Layers: []LayerSpec{{
		ID: "glow", Type: "glow",
		Track:  &Track{Start: 3, End: 8, FadeIn: 2, FadeOut: 2},
		Params: map[string]any{"strength": 0.5},
	}}}
	r, err := NewRenderer(s, pr)
	if err != nil {
		t.Fatal(err)
	}
	// frame 3 is the start of fade-in, 8 the start of fade-out: both are 0,
	// the middle is full, and outside frames equal the unmodified source.
	src := s.Pix[2]
	for _, i := range []int{2, 3, 8} {
		src = s.Pix[i]
		out := r.Frame(i)
		for k := 3; k < len(src); k += 4 {
			if out[k] != src[k] {
				t.Fatalf("track frame %d should be inactive at alpha %d (%d vs %d)", i, k, out[k], src[k])
			}
		}
	}
	a := r.Frame(5)
	sameAlpha := true
	for k := 3; k < len(src); k += 4 {
		if a[k] != src[k] {
			sameAlpha = false
			break
		}
	}
	if sameAlpha {
		t.Fatal("track middle should render the effect")
	}
}

func TestTrackSeamRendered(t *testing.T) {
	s := synthSeq(40, 24, 12)
	pr := &Preset{Name: "seam", Seed: 7, RNG: "layer", Layers: []LayerSpec{{
		ID: "glow", Type: "glow",
		Track:  &Track{Start: 8, End: 3, FadeIn: 2, FadeOut: 2},
		Params: map[string]any{"strength": 0.5, "pulse": 0.3},
	}}}
	r, err := NewRenderer(s, pr)
	if err != nil {
		t.Fatal(err)
	}
	a, b := r.FrameAt(0, 0), r.FrameAt(0, 1)
	for k := range a {
		if a[k] != b[k] {
			t.Fatalf("tracked loop seam differs at byte %d: %d vs %d", k, a[k], b[k])
		}
	}
}
