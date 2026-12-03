package engine

import (
	"embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"path"
	"sort"
	"strings"
)

// LayerSpec is one layer of a preset.
type LayerSpec struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Name    string         `json:"name,omitempty"`
	Enabled *bool          `json:"enabled,omitempty"`
	Seed    *int64         `json:"seed,omitempty"`
	Track   *Track         `json:"track,omitempty"`
	Params  map[string]any `json:"params"`
}

func (l *LayerSpec) On() bool { return l.Enabled == nil || *l.Enabled }

// Preset is a named stack of layers.
//
//	rng "shared": one numpy-compatible stream seeded with Seed, drawn by the
//	              layers in list order (how postfx_title.py did it; the
//	              built-in 档位 presets use this to stay pixel-identical)
//	rng "layer":  every layer has its own stream, so adding, removing or
//	              reordering one layer never reshuffles another
type Preset struct {
	Name   string      `json:"name"`
	Note   string      `json:"note,omitempty"`
	Seed   int64       `json:"seed"`
	RNG    string      `json:"rng,omitempty"`
	Edge   *float64    `json:"edge,omitempty"` // border fade margin in px (default 14)
	Tint   string      `json:"tint,omitempty"` // "auto" (default) or "#rrggbb"
	Layers []LayerSpec `json:"layers"`
}

// EdgeMargin is the border fade in px.  Built-ins from postfx_title.py set
// 14 explicitly; new presets leave it out (0), because a rectangular fade
// cuts the new wide effects (rings, god rays) into a visible box.  The
// particle layers fade themselves.
func (p *Preset) EdgeMargin() float64 {
	if p.Edge == nil {
		return 0
	}
	return *p.Edge
}

// ParsePreset decodes and validates a preset.
func ParsePreset(b []byte) (*Preset, error) {
	var p Preset
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("预设 JSON 无效: %v", err)
	}
	return &p, p.Validate()
}

func (p *Preset) Validate() error {
	switch p.RNG {
	case "", "layer", "shared":
	default:
		return fmt.Errorf("rng 只能是 layer 或 shared，而不是 %q", p.RNG)
	}
	if p.Tint != "" && p.Tint != "auto" {
		if _, err := parseHex(p.Tint); err != nil {
			return fmt.Errorf("tint %q 不是 #rrggbb", p.Tint)
		}
	}
	seen := map[string]bool{}
	for i := range p.Layers {
		l := &p.Layers[i]
		t, err := checkType(l.Type)
		if err != nil {
			return err
		}
		if l.ID == "" {
			return fmt.Errorf("第 %d 个图层缺少 id", i+1)
		}
		if seen[l.ID] {
			return fmt.Errorf("图层 id %q 重复", l.ID)
		}
		seen[l.ID] = true
		if _, err := fill(t.Params, l.Params); err != nil {
			return fmt.Errorf("图层 %s: %v", l.ID, err)
		}
		if l.Track != nil {
			if l.Track.Start < 0 || l.Track.End < 0 || l.Track.FadeIn < 0 || l.Track.FadeOut < 0 {
				return fmt.Errorf("图层 %s: 轨道帧数不能为负", l.ID)
			}
		}
	}
	return nil
}

func (l *LayerSpec) seed(preset int64) uint64 {
	if l.Seed != nil {
		return uint64(*l.Seed)
	}
	a, b := fnv.New32a(), fnv.New32()
	a.Write([]byte(l.ID))
	b.Write([]byte(l.ID))
	x := uint64(a.Sum32()) | uint64(b.Sum32())<<32
	x ^= uint64(preset) * 0x9e3779b97f4a7c15
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	return x % maxLayerSeed
}

//go:embed presets/*.json
var builtinFS embed.FS

// Builtins returns the built-in presets sorted by name.
func Builtins() []*Preset {
	ents, _ := builtinFS.ReadDir("presets")
	var out []*Preset
	for _, e := range ents {
		b, _ := builtinFS.ReadFile(path.Join("presets", e.Name()))
		p, err := ParsePreset(b)
		if err != nil {
			panic(fmt.Sprintf("built-in preset %s: %v", e.Name(), err))
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Builtin finds a built-in preset by name; "1".."6" are aliases of 档位1..6.
func Builtin(name string) *Preset {
	if len(name) == 1 && name[0] >= '1' && name[0] <= '9' {
		name = "档位" + name
	}
	for _, p := range Builtins() {
		if strings.EqualFold(p.Name, name) {
			return p
		}
	}
	return nil
}

// ---- rendering -------------------------------------------------------------

type prepared struct {
	spec  LayerSpec
	on    bool
	layer Layer
	recol Recolor
}

// Renderer renders frames of one sequence with one preset.  Frame is
// stateless, so frames can be rendered in any order.
type Renderer struct {
	Seq    *Sequence
	Preset *Preset
	ctx    *Context
	layers []prepared
	edge   []float32
}

const maxLayerSeed = 1_000_000_000

func NewRenderer(seq *Sequence, p *Preset) (*Renderer, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	an := seq.Analysis()
	c := &Context{W: seq.W, H: seq.H, N: seq.N, Seq: seq, Analysis: an, sweeps: map[string]*SweepTiming{}}
	c.Tint = Color{V: an.Tint}
	if p.Tint != "" && p.Tint != "auto" {
		v, _ := parseHex(p.Tint)
		c.Tint = Color{V: v}
	}
	// hi = (0.65 * white + 0.35 * tint).astype(float32)
	c.Hi = Color{F32: true}
	for i := range c.Hi.V {
		c.Hi.V[i] = float64(float32(float64(float32(0.65)) + 0.35*c.Tint.V[i]))
	}
	r := &Renderer{Seq: seq, Preset: p, ctx: c, edge: edgeFade(seq.W, seq.H, p.EdgeMargin())}
	shared := NewRNG(uint64(p.Seed))
	for _, spec := range p.Layers {
		t, _ := checkType(spec.Type)
		params, _ := fill(t.Params, spec.Params)
		rng := shared
		if p.RNG != "shared" {
			rng = NewRNG(spec.seed(p.Seed))
		}
		pp := prepared{spec: spec, on: spec.On()}
		if t.NewRecolor != nil {
			pp.recol = t.NewRecolor()
			// disabled layers are still prepared in shared mode so they keep
			// consuming random numbers and nothing else moves
			if err := pp.recol.RecolorPrepare(c, params, rng); err != nil {
				return nil, fmt.Errorf("图层 %s: %v", spec.ID, err)
			}
		} else {
			pp.layer = t.New()
			if err := pp.layer.Prepare(c, params, rng); err != nil {
				return nil, fmt.Errorf("图层 %s: %v", spec.ID, err)
			}
			if s, ok := pp.layer.(*sweepLayer); ok {
				c.sweeps[spec.ID] = &s.timing
			}
		}
		r.layers = append(r.layers, pp)
	}
	return r, nil
}

// Tint reports the accent colour in use (auto or the preset's).
func (r *Renderer) Tint() [3]float64 { return r.ctx.Tint.V }

// Frame renders frame i as straight-alpha RGBA bytes.
func (r *Renderer) Frame(i int) []uint8 {
	return r.frameAt(i, float64(i)/float64(r.Seq.N))
}

// FrameAt renders frame i as if it were at normalized loop time t.  The
// renderer itself always uses t=i/N; tests use FrameAt to compare the two
// loop endpoints without inventing an extra frame.
func (r *Renderer) FrameAt(i int, t float64) []uint8 {
	return r.frameAt(i, t)
}

func (r *Renderer) frameAt(i int, t float64) []uint8 {
	s := r.Seq
	W, H := s.W, s.H
	f := s.Frame(i)
	base := &Surface{R: f.R, G: f.G, B: f.B, A: f.A, Lum: f.Lum}
	var light *Light

	w := &Working{Base: base, W: W, H: H}
	for _, l := range r.layers {
		if !l.on {
			continue
		}
		env := l.spec.trackEnv(i, s.N)
		if env <= 0 {
			continue
		}
		if l.recol != nil {
			var before *Surface
			if env < 1 {
				before = w.Base.Clone()
			}
			l.recol.Apply(r.ctx, w.Base, t)
			if before != nil {
				blendSurface(w.Base, before, env)
			}
			if w.L != nil {
				applyRecolorToLight(w.L, env, func(ls *Surface) { l.recol.Apply(r.ctx, ls, t) })
			}
			continue
		}
		w.Scale = env
		l.layer.Render(r.ctx, f, i, t, w)
	}
	light = w.L

	out := make([]uint8, 4*W*H)
	for k := 0; k < W*H; k++ {
		e := r.edge[k]
		var l0, l1, l2 float32
		if light != nil {
			l0, l1, l2 = max(0, light.V[3*k])*e, max(0, light.V[3*k+1])*e, max(0, light.V[3*k+2])*e
		}
		a := base.A[k]
		la := min(1, max(l0, l1, l2))
		A := a + (1-a)*la
		A = max(A, a)
		for c := 0; c < 3; c++ {
			var rgb float32
			switch c {
			case 0:
				rgb = base.R[k]
			case 1:
				rgb = base.G[k]
			default:
				rgb = base.B[k]
			}
			ls := l0
			if c == 1 {
				ls = l1
			} else if c == 2 {
				ls = l2
			}
			var o float32
			if A > float32(1e-4) {
				o = (rgb*a + ls) / A
			}
			out[4*k+c] = to8(o)
		}
		out[4*k+3] = to8(A)
	}
	return out
}

func to8(x float32) uint8 {
	x = max(0, min(1, x))
	return uint8(math.RoundToEven(float64(x * 255)))
}
