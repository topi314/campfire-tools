package main

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
)

const sampleRate = 44100

// synth makes the sound of a note with a duration in seconds.
type synth func(note int, duration float64) []float64

// Loudness of the overtones for the basic waveforms.
var (
	saw    = overtones(23, func(k int) float64 { return 1 / float64(k) })
	square = overtones(19, func(k int) float64 { return float64(k%2) / float64(k) })
)

func overtones(n int, amp func(k int) float64) []float64 {
	amps := make([]float64, n)
	for i := range amps {
		amps[i] = amp(i + 1)
	}
	return amps
}

func freq(note int) float64 {
	return 440 * math.Pow(2, float64(note-69)/12)
}

func samples(seconds float64) int {
	return int(seconds * sampleRate)
}

// generate calculates n samples from their time in seconds.
func generate(n int, f func(t float64) float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = f(float64(i) / sampleRate)
	}
	return out
}

// scale multiplies x with an envelope and a gain.
func scale(x []float64, env []float64, gain float64) []float64 {
	for i := range x {
		x[i] *= env[i] * gain
	}
	return x
}

// lowPass and highPass are Butterworth filters of second order.
func lowPass(x []float64, cutoff float64) []float64 {
	k := math.Tan(math.Pi * cutoff / sampleRate)
	b := k * k
	return biquad(x, k, b, 2*b, b)
}

func highPass(x []float64, cutoff float64) []float64 {
	return biquad(x, math.Tan(math.Pi*cutoff/sampleRate), 1, -2, 1)
}

func biquad(x []float64, k, b0, b1, b2 float64) []float64 {
	a0 := 1 + math.Sqrt2*k + k*k
	a1 := 2 * (k*k - 1) / a0
	a2 := (1 - math.Sqrt2*k + k*k) / a0
	b0, b1, b2 = b0/a0, b1/a0, b2/a0
	out := make([]float64, len(x))
	var z1, z2 float64
	for i, in := range x {
		y := b0*in + z1
		z1 = b1*in - a1*y + z2
		z2 = b2*in - a2*y
		out[i] = y
	}
	return out
}

// envelope is an attack, an exponential decay to the sustain level, and a release at the end of n samples.
func envelope(n int, attack, decay, sustain, release float64) []float64 {
	env := generate(n, func(t float64) float64 {
		return min(t/max(attack, 1e-4), 1) * (sustain + (1-sustain)*math.Exp(-t/decay))
	})
	fadeOut(env, samples(release))
	return env
}

// fadeOut fades the last n samples to silence.
func fadeOut(x []float64, n int) {
	n = min(n, len(x))
	for i, v := range ramp(1, 0, n) {
		x[len(x)-n+i] *= v
	}
}

// ramp returns n evenly spaced values that include both ends.
func ramp(from, to float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = from
		if n > 1 {
			out[i] += (to - from) * float64(i) / float64(n-1)
		}
	}
	return out
}

// harmonics adds up sine waves. Those above 16 kHz are left out so nothing aliases.
func harmonics(f float64, n int, amps []float64, detune float64) []float64 {
	out := make([]float64, n)
	for i, amp := range amps {
		k := float64(i + 1)
		if amp == 0 || f*k >= 16000 {
			continue
		}
		step := 2 * math.Pi * f * k * (1 + detune) / sampleRate
		for j := range out {
			out[j] += amp * math.Sin(step*float64(j)+k*0.7)
		}
	}
	return out
}

// choir mixes the same waveform at slightly different pitches.
func choir(f float64, n int, amps []float64, detunes ...float64) []float64 {
	out := make([]float64, n)
	for _, detune := range detunes {
		for i, v := range harmonics(f, n, amps, detune) {
			out[i] += v / float64(len(detunes))
		}
	}
	return out
}

func pluck(note int, duration float64) []float64 {
	n := samples(duration + 0.25)
	return scale(lowPass(harmonics(freq(note), n, saw, 0), 3500), envelope(n, 0.003, 0.16, 0.08, 0.2), 0.5)
}

func bell(note int, duration float64) []float64 {
	n := samples(duration + 0.6)
	w := 2 * math.Pi * freq(note)
	x := generate(n, func(t float64) float64 {
		return math.Sin(w*t + math.Sin(w*3*t)*1.2*math.Exp(-t*7))
	})
	return scale(x, envelope(n, 0.004, 0.45, 0.12, 0.5), 0.5)
}

func lead(note int, duration float64) []float64 {
	n := samples(duration + 0.15)
	f := freq(note)
	var phase float64
	x := generate(n, func(t float64) float64 {
		vibrato := 1 + 0.004*math.Sin(2*math.Pi*5.2*t)*min(t/0.3, 1)
		phase += 2 * math.Pi * f * vibrato / sampleRate
		var sum float64
		for i, amp := range square {
			if k := float64(i + 1); amp != 0 && f*k < 16000 {
				sum += amp * math.Sin(k*phase)
			}
		}
		return sum
	})
	return scale(lowPass(x, 2800), envelope(n, 0.012, 0.5, 0.6, 0.12), 0.35)
}

func keys(note int, duration float64) []float64 {
	n := samples(duration + 0.5)
	w := 2 * math.Pi * freq(note)
	x := generate(n, func(t float64) float64 {
		return math.Sin(w*t + math.Sin(w*t)*0.9*math.Exp(-t*3))
	})
	return scale(x, envelope(n, 0.006, 0.9, 0.25, 0.4), 0.4)
}

func pad(note int, duration float64) []float64 {
	n := samples(duration + 0.4)
	x := choir(freq(note), n, saw[:12], -0.004, 0, 0.0045)
	return scale(lowPass(x, 1400), envelope(n, 0.35, 5, 0.8, 0.4), 0.4)
}

func stab(note int, duration float64) []float64 {
	n := samples(duration + 0.12)
	x := choir(freq(note), n, saw, -0.005, 0.005)
	return scale(lowPass(x, 4200), envelope(n, 0.004, 0.14, 0.2, 0.1), 0.45)
}

func bass(note int, duration float64) []float64 {
	n := samples(duration + 0.04)
	x := lowPass(harmonics(freq(note), n, saw, 0), 700)
	for i, v := range harmonics(freq(note), n, []float64{1}, 0) {
		x[i] += 0.6 * v
	}
	return scale(x, envelope(n, 0.005, 0.35, 0.5, 0.04), 0.36)
}

func kick() []float64 {
	var phase float64
	return generate(samples(0.32), func(t float64) float64 {
		phase += 2 * math.Pi * (48 + 110*math.Exp(-t*34)) / sampleRate
		return math.Sin(phase) * math.Exp(-t*13) * 0.72
	})
}

func noise(rng *rand.Rand, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = rng.NormFloat64()
	}
	return out
}

func snare(rng *rand.Rand, soft bool) []float64 {
	decay, gain := 18.0, 0.36
	if soft {
		decay, gain = 26, 0.22
	}
	out := highPass(noise(rng, samples(0.25)), 1500)
	for i := range out {
		t := float64(i) / sampleRate
		out[i] = out[i]*math.Exp(-t*decay)*gain + math.Sin(2*math.Pi*190*t)*math.Exp(-t*28)*0.4
	}
	return out
}

func hat(rng *rand.Rand) []float64 {
	const length = 0.05
	out := highPass(noise(rng, samples(length*4)), 7500)
	for i := range out {
		out[i] *= math.Exp(-float64(i)/sampleRate/length) * 0.2
	}
	return out
}

// reverb adds the echo of a room, which is noise that fades out within seconds.
func reverb(rng *rand.Rand, x []float64, seconds, amount float64) []float64 {
	impulse := noise(rng, samples(seconds))
	for i := range impulse {
		impulse[i] *= math.Exp(-float64(i) / sampleRate * 6 / seconds)
	}
	impulse = lowPass(impulse, 5000)
	var energy float64
	for _, v := range impulse {
		energy += v * v
	}
	out := convolve(x, impulse)
	for i := range out {
		out[i] = x[i] + amount*out[i]/math.Sqrt(energy)
	}
	return out
}

// convolve returns the first len(x) samples of x convolved with an impulse. It works in blocks with an FFT.
func convolve(x, impulse []float64) []float64 {
	size := 1
	for size < 4*len(impulse) {
		size *= 2
	}
	block := size - len(impulse) + 1

	response := make([]complex128, size)
	for i, v := range impulse {
		response[i] = complex(v, 0)
	}
	fft(response, false)

	out := make([]float64, len(x))
	buffer := make([]complex128, size)
	for start := 0; start < len(x); start += block {
		clear(buffer)
		for i, v := range x[start:min(start+block, len(x))] {
			buffer[i] = complex(v, 0)
		}
		fft(buffer, false)
		for i := range buffer {
			buffer[i] *= response[i]
		}
		fft(buffer, true)
		for i := range min(size, len(x)-start) {
			out[start+i] += real(buffer[i]) / float64(size)
		}
	}
	return out
}

// fft transforms x in place. Its length has to be a power of two. The inverse isn't divided by the length.
func fft(x []complex128, inverse bool) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	sign := -2 * math.Pi
	if inverse {
		sign = -sign
	}
	roots := make([]complex128, n/2)
	for i := range roots {
		roots[i] = cmplx.Rect(1, sign*float64(i)/float64(n))
	}
	for size := 2; size <= n; size *= 2 {
		half, step := size/2, n/size
		for start := 0; start < n; start += size {
			for i := range half {
				a, b := x[start+i], x[start+i+half]*roots[i*step]
				x[start+i], x[start+i+half] = a+b, a-b
			}
		}
	}
}
