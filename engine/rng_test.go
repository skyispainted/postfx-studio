package engine

import (
	"reflect"
	"testing"
)

// Reference values from numpy 2.4.6:
//
//	g = np.random.default_rng(7)
//	g.random(), g.integers(1, 4), g.uniform(4, 11), g.choice(3000, size=11, replace=False)
func TestRNGAgainstNumpy(t *testing.T) {
	g := NewRNG(7)
	if v := g.Random(); v != 0.625095466604667 {
		t.Errorf("random %.17g", v)
	}
	if v := g.Integers(1, 4); v != 3 {
		t.Errorf("integers %d", v)
	}
	if v := g.Uniform(4, 11); v != 9.429799831716355 {
		t.Errorf("uniform %.17g", v)
	}
	want := []int64{1498, 2682, 673, 898, 2617, 15, 853, 166, 2463, 2735, 2493}
	if v := g.ChoiceNoReplace(3000, 11); !reflect.DeepEqual(v, want) {
		t.Errorf("choice %v", v)
	}
}
