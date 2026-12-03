package engine

import (
	"math"
	"testing"
	"time"
)

// green-screen synthetic: a white disc with a soft glow, over a noisy green
func greenSeq(W, H, N int) *Sequence {
	s := &Sequence{W: W, H: H, N: N}
	for i := 0; i < N; i++ {
		p := make([]uint8, 4*W*H)
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				dx, dy := float64(x-W/2)/float64(W/4), float64(y-H/2)/float64(H/4)
				d := math.Sqrt(dx*dx + dy*dy)
				a := clamp01(1.3 - d) // opaque core, soft fringe
				n := float64((x*7+y*13+i*5)%5) - 2
				bg := [3]float64{30 + n, 217 + n, 56 + n}
				fg := [3]float64{240, 230, 255}
				k := 4 * (y*W + x)
				for c := 0; c < 3; c++ {
					p[k+c] = uint8(math.Round(a*fg[c] + (1-a)*bg[c]))
				}
				p[k+3] = 255
			}
		}
		s.Pix = append(s.Pix, p)
	}
	return s
}

func TestMatteGreen(t *testing.T) {
	s := greenSeq(160, 90, 12)
	p, err := ParseMatte(nil)
	if err != nil {
		t.Fatal(err)
	}
	m := NewMatter(s, p)
	out, info := m.Frame(0)
	if info.BG != "#1ed938" {
		t.Errorf("backdrop %s", info.BG)
	}
	// corners clear, centre opaque, fringe partial, no green cast in fringe
	at := func(x, y int) []uint8 { k := 4 * (y*s.W + x); return out[k : k+4] }
	if a := at(2, 2)[3]; a != 0 {
		t.Errorf("corner alpha %d", a)
	}
	if a := at(80, 45)[3]; a != 255 {
		t.Errorf("centre alpha %d", a)
	}
	f := at(80+44, 45)
	if f[3] == 0 || f[3] == 255 {
		t.Errorf("fringe alpha %d, want partial", f[3])
	}
	if int(f[1]) > max(int(f[0]), int(f[2]))+3 {
		t.Errorf("fringe still green: %v", f)
	}
}

func TestMatteRangeAndProtect(t *testing.T) {
	s := greenSeq(160, 90, 4)
	p, _ := ParseMatte([]byte(`{"mode":"range","samples":["#1ed938"],"fuzz":30,"protect":["#f0e6ff"]}`))
	m := NewMatter(s, p)
	out, _ := m.Frame(0)
	if out[3] != 0 {
		t.Errorf("corner alpha %d", out[3])
	}
	if a := out[4*(45*160+80)+3]; a != 255 {
		t.Errorf("protected centre alpha %d", a)
	}
}

func TestMatteSpeed(t *testing.T) {
	s := greenSeq(442, 248, 106)
	p, _ := ParseMatte(nil)
	t0 := time.Now()
	m := NewMatter(s, p)
	t1 := time.Now()
	m.Frame(10)
	t.Logf("gate over 106 frames %v, one frame %v", t1.Sub(t0), time.Since(t1))
}

func TestResize(t *testing.T) {
	src := make([]uint8, 4*4*2)
	for k := 0; k < 8; k++ {
		src[4*k], src[4*k+3] = 200, 255
	}
	src[3], src[7] = 0, 0 // two clear pixels with colour that must not bleed
	out, err := ResizeRGBA(src, 4, 2, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if out[0] != 200 || out[3] != 128 || out[4] != 200 || out[7] != 255 {
		t.Errorf("resize %v", out)
	}
}
