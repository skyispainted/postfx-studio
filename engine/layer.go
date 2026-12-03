package engine

import (
	"fmt"
	"math"
)

const tau = 2.0 * math.Pi

// Layer is a light effect.  Prepare runs once per (sequence, preset) and may
// draw from rng; Render adds the effect's light for frame i (t = i/N in
// [0,1)) and must not depend on which frames were rendered before.
type Layer interface {
	Prepare(c *Context, p Params, rng *RNG) error
	Render(c *Context, f *Frame, i int, t float64, w *Working)
}

// LayerType is a registry entry.
type LayerType struct {
	Type   string       `json:"type"`
	Label  string       `json:"label"`
	Group  string       `json:"group"`
	Help   string       `json:"help"`
	Params []ParamSpec  `json:"params"`
	New    func() Layer `json:"-"`
	// NewRecolor, when set, is used instead of New: the layer changes pixels.
	NewRecolor func() Recolor `json:"-"`
}

var registry []*LayerType

func register(t *LayerType) { registry = append(registry, t) }

// LayerTypes lists every layer type in registration order.
func LayerTypes() []*LayerType { return registry }

func layerType(name string) *LayerType {
	for _, t := range registry {
		if t.Type == name {
			return t
		}
	}
	return nil
}

// Context is what layers see of the sequence and of each other.
type Context struct {
	W, H, N int
	Seq     *Sequence
	*Analysis
	Tint Color // float64 accent colour
	Hi   Color // float32 highlight colour

	sweeps map[string]*SweepTiming
}

// Color resolves a colour parameter: "tint", "hi" or "#rrggbb".
func (c *Context) Color(s string) Color {
	switch s {
	case "tint":
		return c.Tint
	case "hi", "":
		return c.Hi
	}
	v, err := parseHex(s)
	if err != nil {
		return c.Hi
	}
	return Color{V: v, F32: true}
}

// SweepTiming is published by sweep layers so other layers (the flare) can
// light up exactly when a band passes over a point.
type SweepTiming struct {
	Count       int
	Slope       float64
	Start, Span float64 // band centre travels Start -> Start+Span along u = x + Slope*y
	Travel      float64 // fraction of each sub-cycle spent travelling
}

// Crossing returns the loop time at which pass k of the sweep crosses (x, y),
// or ok=false if the band never covers that point.
func (s *SweepTiming) Crossing(k int, x, y float64) (tc float64, ok bool) {
	ua := x + s.Slope*y
	rel := (ua - s.Start) / s.Span
	if rel < 0.0 || rel > 1.0 {
		return 0, false
	}
	active := s.Travel / float64(s.Count)
	return math.Mod(float64(k)/float64(s.Count)+active*rel, 1.0), true
}

func (c *Context) Sweep(id string) *SweepTiming {
	return c.sweeps[id]
}

// edgeFade == the smoothstep that fades added light to zero at the border.
func edgeFade(W, H int, margin float64) []float32 {
	ef := make([]float32, W*H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			d := min(min(y, H-1-y), min(x, W-1-x))
			var s float32
			if margin > 0 {
				s = float32(d) / float32(margin)
			} else {
				s = 1
			}
			s = max(0, min(1, s))
			ef[y*W+x] = s * s * (3 - 2*s)
		}
	}
	return ef
}

func checkType(name string) (*LayerType, error) {
	t := layerType(name)
	if t == nil {
		return nil, fmt.Errorf("未知图层类型 %q", name)
	}
	return t, nil
}
