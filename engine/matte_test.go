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

func TestMatteDefaultIsRange(t *testing.T) {
	p, err := ParseMatte(nil)
	if err != nil || p.Mode != "range" || p.Fuzz != 40 {
		t.Fatalf("default matte %+v %v", p, err)
	}
	s := greenSeq(160, 90, 4)
	out, _ := NewMatter(s, p).Frame(0)
	if out[3] != 0 || out[4*(45*160+80)+3] != 255 {
		t.Errorf("range default: corner %d centre %d", out[3], out[4*(45*160+80)+3])
	}
}

func TestMatteGreen(t *testing.T) {
	s := greenSeq(160, 90, 12)
	p, err := ParseMatte([]byte(`{"mode":"unmix"}`))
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
	p, _ := ParseMatte([]byte(`{"mode":"unmix"}`))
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

// A 4:2:0 fringe shifts chroma at the backdrop's brightness; real light also
// changes brightness.  Defringe must drop the first and keep the second.
func TestMatteDefringe(t *testing.T) {
	W, H := 64, 32
	s := &Sequence{W: W, H: H, N: 1}
	p := make([]uint8, 4*W*H)
	bg := [3]uint8{27, 215, 55}
	for k := 0; k < W*H; k++ {
		p[4*k], p[4*k+1], p[4*k+2], p[4*k+3] = bg[0], bg[1], bg[2], 255
	}
	set := func(x0, x1 int, c [3]uint8) {
		for y := 12; y < 20; y++ {
			for x := x0; x < x1; x++ {
				k := 4 * (y*W + x)
				p[k], p[k+1], p[k+2] = c[0], c[1], c[2]
			}
		}
	}
	set(20, 44, [3]uint8{240, 235, 250}) // opaque subject
	set(14, 20, [3]uint8{60, 205, 62})   // fringe: chroma shifted, same luma as the key
	set(44, 50, [3]uint8{90, 225, 70})   // glow: brighter than the key
	s.Pix = [][]uint8{p}
	at := func(json string, x int) uint8 {
		mp, err := ParseMatte([]byte(json))
		if err != nil {
			t.Fatal(err)
		}
		out, _ := NewMatter(s, mp).Frame(0)
		return out[4*(16*W+x)+3]
	}
	before := at(`{"mode":"unmix","defringe":0,"subject":false}`, 16)
	if before < 10 {
		t.Fatalf("test setup: fringe alpha %d without defringe", before)
	}
	if a := at(`{"mode":"unmix","subject":false}`, 16); int(a)*10 > int(before) {
		t.Errorf("fringe alpha %d with defringe (was %d), want at least 90%% less", a, before)
	}
	if a := at(`{"mode":"unmix","subject":false}`, 46); a == 0 {
		t.Errorf("glow removed by defringe")
	}
	if a := at(`{"mode":"unmix","subject":false}`, 30); a < 240 {
		t.Errorf("subject alpha %d", a)
	}
}

// On a green key the red channel sits near 0, so codec noise of a few levels
// toward 0 must not turn into opacity.
func TestMatteNoSpeckleInEmptyChannel(t *testing.T) {
	W, H := 48, 32
	s := &Sequence{W: W, H: H, N: 1}
	p := make([]uint8, 4*W*H)
	for k := 0; k < W*H; k++ {
		r := uint8(14)
		if k%7 == 0 {
			r = 7 // dark speck: 7 levels below the key's red
		}
		p[4*k], p[4*k+1], p[4*k+2], p[4*k+3] = r, 188, 51, 255
	}
	for y := 10; y < 22; y++ {
		for x := 18; x < 30; x++ {
			k := 4 * (y*W + x)
			p[k], p[k+1], p[k+2] = 240, 235, 250
		}
	}
	s.Pix = [][]uint8{p}
	mp, _ := ParseMatte([]byte(`{"mode":"unmix","subject":false,"speck":0,"samples":["#0ebc33"]}`))
	out, _ := NewMatter(s, mp).Frame(0)
	worst := uint8(0)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if x >= 16 && x < 32 && y >= 8 && y < 24 {
				continue
			}
			worst = max(worst, out[4*(y*W+x)+3])
		}
	}
	if worst > 8 {
		t.Errorf("backdrop speckle alpha %d", worst)
	}
	if a := out[4*(16*W+24)+3]; a < 240 {
		t.Errorf("subject alpha %d", a)
	}
}
