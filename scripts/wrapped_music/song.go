package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os/exec"
	"path/filepath"
)

// stereo is the left and the right channel.
type stereo [2][]float64

// tone is a note of a melody. Its start and length are in steps, 16 of them are a bar.
type tone struct {
	step   int
	note   int
	length float64
}

type song struct {
	step  float64 // in seconds
	swing float64 // how many steps every other eighth comes late
	music stereo
	drums stereo
	kicks []float64
	rng   *rand.Rand
}

func newSong(bpm float64, bars int, swing float64) *song {
	s := &song{
		step:  60 / bpm / 4,
		swing: swing,
		// Always the same noise, so a track doesn't change when it is generated again.
		rng: rand.New(rand.NewPCG(2026, uint64(bpm))),
	}
	n := samples(float64(bars*16) * s.step)
	for c := range 2 {
		s.music[c] = make([]float64, n)
		s.drums[c] = make([]float64, n)
	}
	return s
}

func (s *song) time(bar, step int) float64 {
	t := float64(bar*16 + step)
	if step%4 == 2 {
		t += s.swing
	}
	return t * s.step
}

// add mixes a sound into a bus. pan goes from -1 for left to 1 for right.
func (s *song) add(bus stereo, sound []float64, bar, step int, gain, pan float64) {
	start := samples(s.time(bar, step))
	left := gain * math.Sqrt((1-pan)/2) * 1.414
	right := gain * math.Sqrt((1+pan)/2) * 1.414
	for i, v := range sound[:max(min(len(sound), len(bus[0])-start), 0)] {
		bus[0][start+i] += v * left
		bus[1][start+i] += v * right
	}
}

func (s *song) note(sound synth, note, bar, step int, length, gain, pan float64) {
	s.add(s.music, sound(note, length*s.step), bar, step, gain, pan)
}

// melody plays a tune, transposed by some half tones.
func (s *song) melody(sound synth, bar int, tune []tone, transpose int, gain, pan float64) {
	for _, t := range tune {
		s.note(sound, t.note+transpose, bar, t.step, t.length, gain, pan)
	}
}

// beat is the drums of a bar: the steps of each one.
type beat struct {
	kicks  []int
	snares []int
	hats   []int
	soft   bool
}

func (s *song) beat(bar int, b beat, gain float64) {
	for _, step := range b.kicks {
		s.add(s.drums, kick(), bar, step, gain, 0)
		s.kicks = append(s.kicks, s.time(bar, step))
	}
	for _, step := range b.snares {
		s.add(s.drums, snare(s.rng, b.soft), bar, step, gain, 0)
	}
	for i, step := range b.hats {
		accent := 1.0
		if i%2 == 1 {
			accent = 0.6
		}
		s.add(s.drums, hat(s.rng), bar, step, gain*accent, 0.25)
	}
}

// master is how a song is mixed: the seconds and amount of reverb, and how much the music dips on every kick.
type master struct {
	room float64
	wet  float64
	duck float64
}

func (s *song) mix(m master) stereo {
	// The dips keep the beat clear.
	level := ramp(1, 1, len(s.music[0]))
	for _, k := range s.kicks {
		dip := level[min(samples(k), len(level)):]
		dip = dip[:min(samples(0.22), len(dip))]
		for i, v := range ramp(0, 1, len(dip)) {
			dip[i] = min(dip[i], 1-m.duck*(1-v)*(1-v))
		}
	}
	var out stereo
	for c := range out {
		out[c] = reverb(s.rng, scale(s.music[c], level, 1), m.room, m.wet)
		for i := range out[c] {
			out[c][i] = math.Tanh(0.5 * (out[c][i] + s.drums[c][i]))
		}
		fadeOut(out[c], samples(0.02))
	}
	return out
}

// save writes the song as an MP3 file with ffmpeg.
func (s *song) save(dir, name, title string, m master) error {
	mix := s.mix(m)
	pcm := make([]byte, 0, len(mix[0])*8)
	for i := range mix[0] {
		for c := range mix {
			pcm = binary.LittleEndian.AppendUint32(pcm, math.Float32bits(float32(mix[c][i])))
		}
	}

	rate := fmt.Sprint(sampleRate)
	cmd := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "f32le", "-ar", rate, "-ac", "2", "-i", "-",
		// Keep the melodies audible on phone speakers: less low end, more presence.
		"-af", "highpass=f=35,lowshelf=f=140:g=-4,highshelf=f=2200:g=5,"+
			"loudnorm=I=-16:TP=-3:LRA=11,alimiter=limit=0.75:level=false", "-ar", rate, "-b:a", "128k",
		"-metadata", "title="+title, "-metadata", "artist=Campfire Tools", filepath.Join(dir, name+".mp3"),
	)
	cmd.Stdin = bytes.NewReader(pcm)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to encode %s: %w\n%s", name, err, out)
	}
	fmt.Printf("%s: %.1fs\n", title, float64(len(mix[0]))/sampleRate)
	return nil
}
