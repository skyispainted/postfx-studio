package engine

import "math/bits"

// A bit-exact port of numpy.random.default_rng(seed): SeedSequence -> PCG64,
// plus the Generator methods the built-in layers draw from.  Exactness matters
// because presets migrated from postfx_title.py must reproduce its frames
// pixel for pixel.

const (
	ssInitA    = 0x43b0d7e5
	ssMultA    = 0x931e8875
	ssInitB    = 0x8b51f9dd
	ssMultB    = 0x58f38ded
	ssMixMultL = 0xca01f9dd
	ssMixMultR = 0x4973f715
	ssPoolSize = 4
)

// seedState returns SeedSequence(seed).generate_state(4, uint64).
func seedState(seed uint64) [4]uint64 {
	var entropy []uint32
	if seed == 0 {
		entropy = []uint32{0}
	}
	for s := seed; s > 0; s >>= 32 {
		entropy = append(entropy, uint32(s))
	}
	hashConst := uint32(ssInitA)
	hashmix := func(v uint32) uint32 {
		v ^= hashConst
		hashConst *= ssMultA
		v *= hashConst
		v ^= v >> 16
		return v
	}
	mix := func(x, y uint32) uint32 {
		r := ssMixMultL*x - ssMixMultR*y
		r ^= r >> 16
		return r
	}
	var pool [ssPoolSize]uint32
	for i := range pool {
		if i < len(entropy) {
			pool[i] = hashmix(entropy[i])
		} else {
			pool[i] = hashmix(0)
		}
	}
	for src := range pool {
		for dst := range pool {
			if src != dst {
				pool[dst] = mix(pool[dst], hashmix(pool[src]))
			}
		}
	}
	for src := ssPoolSize; src < len(entropy); src++ {
		for dst := range pool {
			pool[dst] = mix(pool[dst], hashmix(entropy[src]))
		}
	}
	var words [8]uint32
	hc := uint32(ssInitB)
	for i := range words {
		v := pool[i%ssPoolSize]
		v ^= hc
		hc *= ssMultB
		v *= hc
		v ^= v >> 16
		words[i] = v
	}
	var out [4]uint64
	for i := range out {
		out[i] = uint64(words[2*i]) | uint64(words[2*i+1])<<32
	}
	return out
}

// RNG is numpy's PCG64 bit generator with the Generator helpers on top.
type RNG struct {
	hi, lo       uint64 // 128-bit state
	incHi, incLo uint64
	hasU32       bool
	u32          uint32
}

const pcgMultHi, pcgMultLo = 2549297995355413924, 4865540595714422341

func (r *RNG) step() {
	h, l := bits.Mul64(r.lo, pcgMultLo)
	h += r.hi*pcgMultLo + r.lo*pcgMultHi
	var c uint64
	l, c = bits.Add64(l, r.incLo, 0)
	h, _ = bits.Add64(h, r.incHi, c)
	r.hi, r.lo = h, l
}

// NewRNG == numpy.random.default_rng(seed).
func NewRNG(seed uint64) *RNG {
	s := seedState(seed)
	r := &RNG{}
	// pcg_setseq_128_srandom_r(initstate=s0:s1, initseq=s2:s3)
	r.incHi = s[2]<<1 | s[3]>>63
	r.incLo = s[3]<<1 | 1
	r.step()
	var c uint64
	r.lo, c = bits.Add64(r.lo, s[1], 0)
	r.hi, _ = bits.Add64(r.hi, s[0], c)
	r.step()
	return r
}

func (r *RNG) Uint64() uint64 {
	r.step()
	return bits.RotateLeft64(r.hi^r.lo, -int(r.hi>>58))
}

func (r *RNG) Uint32() uint32 {
	if r.hasU32 {
		r.hasU32 = false
		return r.u32
	}
	v := r.Uint64()
	r.hasU32 = true
	r.u32 = uint32(v >> 32)
	return uint32(v)
}

// Random == Generator.random().
func (r *RNG) Random() float64 {
	return float64(r.Uint64()>>11) * (1.0 / 9007199254740992.0)
}

// Uniform == Generator.uniform(low, high).
func (r *RNG) Uniform(low, high float64) float64 {
	return low + (high-low)*r.Random()
}

// bounded returns a value in [0, rng] (inclusive), numpy's Lemire path.
func (r *RNG) bounded(rng uint64) uint64 {
	if rng == 0 {
		return 0
	}
	if rng <= 0xFFFFFFFF {
		if rng == 0xFFFFFFFF {
			return uint64(r.Uint32())
		}
		excl := uint32(rng) + 1
		m := uint64(r.Uint32()) * uint64(excl)
		left := uint32(m)
		if left < excl {
			thr := (^uint32(0) - uint32(rng)) % excl
			for left < thr {
				m = uint64(r.Uint32()) * uint64(excl)
				left = uint32(m)
			}
		}
		return m >> 32
	}
	if rng == ^uint64(0) {
		return r.Uint64()
	}
	excl := rng + 1
	h, l := bits.Mul64(r.Uint64(), excl)
	if l < excl {
		thr := (^uint64(0) - rng) % excl
		for l < thr {
			h, l = bits.Mul64(r.Uint64(), excl)
		}
	}
	return h
}

// Integers == Generator.integers(low, high) (high exclusive).
func (r *RNG) Integers(low, high int64) int64 {
	if high <= low {
		return low
	}
	return low + int64(r.bounded(uint64(high-low-1)))
}

// ChoiceNoReplace == Generator.choice(pop, size, replace=False).
func (r *RNG) ChoiceNoReplace(pop, size int) []int64 {
	if size <= 0 || pop <= 0 {
		return nil
	}
	if size > pop {
		size = pop
	}
	idx := make([]int64, size)
	if pop > 10000 && size > pop/50 {
		all := make([]int64, pop)
		for i := range all {
			all[i] = int64(i)
		}
		first := pop - size
		if first < 1 {
			first = 1
		}
		r.shuffle(all, first)
		copy(idx, all[pop-size:])
		return idx
	}
	// Floyd's algorithm with numpy's open-addressing hash set
	setSize := uint64(1.2 * float64(size))
	mask := genMask(setSize)
	hs := make([]uint64, mask+1)
	for i := range hs {
		hs[i] = ^uint64(0)
	}
	for j := pop - size; j < pop; j++ {
		val := r.bounded(uint64(j))
		loc := val & mask
		for hs[loc] != ^uint64(0) && hs[loc] != val {
			loc = (loc + 1) & mask
		}
		if hs[loc] == ^uint64(0) {
			hs[loc] = val
			idx[j-pop+size] = int64(val)
		} else {
			loc = uint64(j) & mask
			for hs[loc] != ^uint64(0) {
				loc = (loc + 1) & mask
			}
			hs[loc] = uint64(j)
			idx[j-pop+size] = int64(j)
		}
	}
	r.shuffle(idx, 1)
	return idx
}

func (r *RNG) shuffle(data []int64, first int) {
	for i := len(data) - 1; i >= first; i-- {
		j := r.bounded(uint64(i))
		data[i], data[j] = data[j], data[i]
	}
}

func genMask(max uint64) uint64 {
	mask := max
	mask |= mask >> 1
	mask |= mask >> 2
	mask |= mask >> 4
	mask |= mask >> 8
	mask |= mask >> 16
	mask |= mask >> 32
	return mask
}
