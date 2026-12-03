package engine

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParamSpec describes one layer parameter; the web UI builds its controls
// from these.
type ParamSpec struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Type    string  `json:"type"` // float | int | color | layer
	Min     float64 `json:"min,omitempty"`
	Max     float64 `json:"max,omitempty"`
	Step    float64 `json:"step,omitempty"`
	Default any     `json:"default"`
	Help    string  `json:"help,omitempty"`
	Of      string  `json:"of,omitempty"` // for type=layer: the layer type it refers to
}

// Params is a layer's parameter values with defaults filled in.
type Params map[string]any

func (p Params) F(k string) float64 {
	switch v := p[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	case bool:
		if v {
			return 1
		}
	}
	return 0
}

func (p Params) I(k string) int { return int(math.Round(p.F(k))) }

func (p Params) S(k string) string {
	if s, ok := p[k].(string); ok {
		return s
	}
	return ""
}

// fill returns a copy with defaults for missing keys, numbers clamped to
// their range and ints rounded.
func fill(specs []ParamSpec, in map[string]any) (Params, error) {
	out := Params{}
	for _, s := range specs {
		v, ok := in[s.Key]
		if !ok || v == nil {
			v = s.Default
		}
		switch s.Type {
		case "float", "int":
			f, err := toFloat(v)
			if err != nil {
				return nil, fmt.Errorf("参数 %s: %v", s.Key, err)
			}
			if s.Max > s.Min {
				f = math.Max(s.Min, math.Min(s.Max, f))
			}
			if s.Type == "int" {
				f = math.Round(f)
			}
			out[s.Key] = f
		default:
			str, _ := v.(string)
			if s.Type == "color" {
				if _, err := parseHex(str); err != nil && str != "tint" && str != "hi" {
					return nil, fmt.Errorf("参数 %s: 颜色 %q 无效", s.Key, str)
				}
			}
			out[s.Key] = str
		}
	}
	return out, nil
}

func toFloat(v any) (float64, error) {
	switch x := v.(type) {
	case float64:
		return x, nil
	case int:
		return float64(x), nil
	case int64:
		return float64(x), nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		return strconv.ParseFloat(x, 64)
	}
	return 0, fmt.Errorf("不是数字: %v", v)
}

// Color is an RGB light colour.  F32 marks colours that the reference
// implementation held as float32 arrays (hi, white, picked colours): numpy
// arithmetic with them stays in float32 until a float64 value is involved.
type Color struct {
	V   [3]float64
	F32 bool
}

// MulWeak multiplies by a Python float (keeps the colour's precision).
func (c Color) MulWeak(k float64) Color {
	if c.F32 {
		for i := range c.V {
			c.V[i] = float64(float32(c.V[i]) * float32(k))
		}
		return c
	}
	for i := range c.V {
		c.V[i] *= k
	}
	return c
}

// MulStrong multiplies by a numpy float64 scalar: the result is float64.
func (c Color) MulStrong(k float64) Color {
	for i := range c.V {
		c.V[i] *= k
	}
	c.F32 = false
	return c
}

func parseHex(s string) ([3]float64, error) {
	var v [3]float64
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return v, fmt.Errorf("bad colour")
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return v, err
	}
	for i := 0; i < 3; i++ {
		v[i] = float64(float32(uint8(n>>(16-8*i))) / 255)
	}
	return v, nil
}

// decimal rounds to 12 significant digits, so 1-0.2 is the 0.8 a person (and
// the Python literal) means.
func decimal(x float64) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 12, 64), 64)
	return f
}
