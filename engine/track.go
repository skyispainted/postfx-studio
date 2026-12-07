package engine

import "math"

// Track places a layer on the loop timeline.  Start and End are inclusive
// frame numbers in [0, N-1]; End < Start means the clip crosses the loop
// seam (e.g. 80 -> 20).  FadeIn/FadeOut are lengths in frames.
//
// A layer without a Track spans the whole loop and never fades, so presets
// written before tracks existed render exactly as before.
type Track struct {
	Start   int `json:"start"`
	End     int `json:"end"`
	FadeIn  int `json:"fadeIn,omitempty"`
	FadeOut int `json:"fadeOut,omitempty"`
}

func smoothstep01(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}

// trackEnv is the layer's opacity envelope at frame i.  It is computed from
// integer frames, so i=N is the same loop point as i=0 even when the clip
// crosses the seam.
func (l LayerSpec) trackEnv(i, N int) float64 {
	if l.Track == nil || N <= 0 {
		return 1
	}
	start := max(0, min(N-1, l.Track.Start))
	end := max(0, min(N-1, l.Track.End))
	length := (end-start+N)%N + 1
	rel := (i - start) % N
	if rel < 0 {
		rel += N
	}
	if rel >= length {
		return 0
	}
	env := 1.0
	if l.Track.FadeIn > 0 {
		env = math.Min(env, smoothstep01(float64(rel)/float64(l.Track.FadeIn)))
	}
	if l.Track.FadeOut > 0 {
		env = math.Min(env, smoothstep01(float64(length-1-rel)/float64(l.Track.FadeOut)))
	}
	return env
}

// TrackInfo describes a track for the UI, with the frame count applied.
func (l LayerSpec) TrackInfo(N int) (start, end, fadeIn, fadeOut int) {
	if l.Track == nil || N <= 0 {
		return 0, max(0, N-1), 0, 0
	}
	start = max(0, min(N-1, l.Track.Start))
	end = max(0, min(N-1, l.Track.End))
	return start, end, max(0, l.Track.FadeIn), max(0, l.Track.FadeOut)
}

// FrameRange is the export/preview range defined by the base layer's track.
// Presets without a base layer keep the whole sequence.
func (p *Preset) FrameRange(N int) (start, end int) {
	if N <= 0 {
		return 0, 0
	}
	for _, l := range p.Layers {
		if l.Type != "base" {
			continue
		}
		start, end, _, _ = l.TrackInfo(N)
		if start > end {
			return 0, N - 1
		}
		return start, end
	}
	return 0, N - 1
}
