// Command wrapped_music generates the default music for club Wrapped videos.
//
// The tracks are original: every note and sound is synthesized by this program, no samples or existing melodies are
// used. It needs ffmpeg. Run it in the root of the repository:
//
//	go run ./scripts/wrapped_music
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"sync"
)

func main() {
	out := flag.String("out", "server/web/static/music", "folder for the MP3 files")
	flag.Parse()

	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create the output folder: %w", err)
	}

	tracks := []func(dir string) error{morningWalk, nightRaid, campfireGlow, victoryLap}
	errs := make([]error, len(tracks))
	var wg sync.WaitGroup
	for i, track := range tracks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = track(dir)
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

// every returns the steps of a bar from start on, with a distance of by.
func every(start, by int) []int {
	var steps []int
	for step := start; step < 16; step += by {
		steps = append(steps, step)
	}
	return steps
}

// Bright and friendly, C major, 116 bpm.
func morningWalk(dir string) error {
	const bars = 40
	s := newSong(116, bars, 0)
	chords := [][]int{{60, 64, 67}, {57, 60, 64}, {53, 57, 60}, {55, 59, 62}}
	roots := []int{36, 33, 29, 31}
	tune := [][]tone{
		{{0, 76, 3}, {3, 79, 3}, {6, 81, 4}, {12, 79, 4}},
		{{0, 76, 4}, {6, 72, 2}, {8, 74, 6}},
		{{0, 72, 3}, {3, 74, 3}, {6, 77, 4}, {12, 76, 2}, {14, 74, 2}},
		{{0, 74, 6}, {8, 71, 3}, {11, 74, 5}},
		{{0, 79, 3}, {3, 76, 3}, {6, 84, 5}, {12, 83, 4}},
		{{0, 81, 4}, {6, 79, 2}, {8, 76, 6}},
		{{0, 77, 3}, {3, 76, 3}, {6, 74, 4}, {12, 72, 4}},
		{{0, 74, 4}, {4, 79, 10}},
	}
	for bar := range bars {
		c, root := chords[bar%4], roots[bar%4]
		quiet := bar < 4 || bar >= 20 && bar < 24
		for i, note := range []int{c[0], c[1], c[2], c[1] + 12, c[2], c[1], c[0] + 12, c[2]} {
			pan := 0.35
			if i%2 == 1 {
				pan = -pan
			}
			s.note(pluck, note+12, bar, i*2, 2, 0.32, pan)
		}
		for _, note := range c {
			s.note(pad, note, bar, 0, 16, 0.2, 0)
		}
		if bar >= 4 {
			for _, t := range []tone{{step: 0}, {step: 3}, {step: 6, note: 12}, {step: 8}, {step: 11}, {step: 14, note: 7}} {
				s.note(bass, root+t.note, bar, t.step, 2, 0.45, 0)
			}
		}
		if bar >= 8 && !quiet {
			s.melody(bell, bar, tune[bar%8], 0, 0.62, 0)
		}
		if bar >= 28 {
			s.melody(lead, bar, tune[bar%8], -12, 0.24, 0.2)
		}
		if quiet {
			s.beat(bar, beat{hats: every(0, 4)}, 0.7)
			continue
		}
		b := beat{kicks: []int{0, 7, 8}, snares: []int{4, 12}, hats: every(0, 2)}
		if bar%2 == 1 {
			b.kicks = []int{0, 8, 10}
		}
		s.beat(bar, b, 0.75)
	}
	return s.save(dir, "morning-walk", "Morning Walk", master{room: 1.4, wet: 0.25, duck: 0.35})
}

// Driving synthwave, A minor, 108 bpm.
func nightRaid(dir string) error {
	const bars = 36
	s := newSong(108, bars, 0)
	chords := [][]int{{57, 60, 64}, {53, 57, 60}, {50, 53, 57}, {52, 56, 59}}
	roots := []int{33, 29, 26, 28}
	tune := [][]tone{
		{{0, 69, 6}, {6, 72, 2}, {8, 76, 8}},
		{{0, 77, 4}, {4, 76, 4}, {8, 72, 8}},
		{{0, 74, 6}, {6, 77, 2}, {8, 81, 6}, {14, 79, 2}},
		{{0, 80, 6}, {6, 76, 2}, {8, 71, 8}},
		{{0, 81, 6}, {6, 79, 2}, {8, 76, 4}, {12, 72, 4}},
		{{0, 77, 8}, {8, 81, 4}, {12, 84, 4}},
		{{0, 81, 4}, {4, 77, 4}, {8, 74, 8}},
		{{0, 76, 4}, {4, 80, 4}, {8, 83, 8}},
	}
	for bar := range bars {
		c, root := chords[bar%4], roots[bar%4]
		for _, note := range c {
			s.note(pad, note, bar, 0, 16, 0.36, 0)
			s.note(pad, note+12, bar, 0, 16, 0.12, 0.4)
		}
		for _, step := range every(0, 2) {
			note := root
			if step%8 == 6 {
				note += 12
			}
			s.note(bass, note, bar, step, 1.6, 0.5, 0)
		}
		if bar >= 4 {
			for i := range 16 {
				note := c[[]int{0, 2, 1, 2}[i%4]] + 12
				if i%8 == 7 {
					note += 12
				}
				s.note(pluck, note, bar, i, 1, 0.2, 0.5*math.Sin(float64(i+bar)))
			}
		}
		quiet := bar >= 20 && bar < 24
		if bar >= 8 && !quiet {
			s.melody(lead, bar, tune[bar%8], 0, 0.55, 0)
		}
		if bar >= 28 {
			s.melody(bell, bar, tune[bar%8], 12, 0.2, -0.3)
		}
		switch {
		case quiet:
			s.beat(bar, beat{kicks: []int{0, 8}}, 0.7)
		case bar >= 2:
			b := beat{kicks: []int{0, 8}, snares: []int{4, 12}, hats: every(0, 2)}
			if bar%4 == 3 {
				b.kicks = []int{0, 6, 8}
			}
			s.beat(bar, b, 0.8)
		}
	}
	return s.save(dir, "night-raid", "Night Raid", master{room: 2, wet: 0.32, duck: 0.35})
}

// Warm and laid back, F major sevenths, 80 bpm with swing.
func campfireGlow(dir string) error {
	const bars = 28
	s := newSong(80, bars, 0.35)
	chords := [][]int{{53, 57, 60, 64}, {52, 55, 59, 62}, {50, 53, 57, 60}, {48, 52, 55, 59}}
	roots := []int{29, 28, 26, 24}
	tune := [][]tone{
		{{2, 76, 2}, {4, 79, 4}, {10, 77, 2}, {12, 76, 4}},
		{{0, 74, 6}, {8, 71, 2}, {10, 74, 6}},
		{{2, 72, 2}, {4, 76, 4}, {10, 74, 2}, {12, 72, 4}},
		{{0, 71, 4}, {6, 67, 8}},
		{{0, 81, 3}, {4, 79, 2}, {6, 76, 6}, {14, 77, 2}},
		{{0, 79, 6}, {8, 74, 6}},
		{{2, 77, 2}, {4, 76, 2}, {6, 74, 4}, {12, 69, 4}},
		{{0, 71, 4}, {4, 72, 10}},
	}
	for bar := range bars {
		c, root := chords[bar%4], roots[bar%4]
		for i, note := range c {
			pan := (float64(i) - 1.5) * 0.25
			s.note(keys, note+12, bar, 0, 7, 0.36, pan)
			s.note(keys, note+12, bar, 10, 5, 0.26, pan)
		}
		s.note(bass, root+12, bar, 0, 6, 0.5, 0)
		s.note(bass, root+12, bar, 7, 2, 0.34, 0)
		s.note(bass, root+19, bar, 10, 5, 0.4, 0)
		if bar >= 4 && (bar < 16 || bar >= 20) {
			s.melody(bell, bar, tune[bar%8], 0, 0.42, 0.15)
		}
		if bar >= 20 {
			for _, note := range c {
				s.note(pad, note, bar, 0, 16, 0.14, 0)
			}
		}
		if bar >= 2 {
			b := beat{kicks: []int{0, 10}, snares: []int{4, 12}, hats: every(0, 2), soft: true}
			if bar%2 == 1 {
				b.kicks = []int{0, 7, 10}
			}
			s.beat(bar, b, 0.62)
		}
	}
	return s.save(dir, "campfire-glow", "Campfire Glow", master{room: 1.8, wet: 0.3, duck: 0.25})
}

// Energetic house, D major, 126 bpm.
func victoryLap(dir string) error {
	const bars = 44
	s := newSong(126, bars, 0)
	chords := [][]int{{59, 62, 66}, {55, 59, 62}, {62, 66, 69}, {57, 61, 64}}
	roots := []int{35, 31, 38, 33}
	tune := [][]tone{
		{{0, 78, 2}, {3, 78, 2}, {6, 81, 4}, {11, 78, 2}, {14, 76, 2}},
		{{0, 74, 2}, {3, 76, 2}, {6, 79, 6}},
		{{0, 78, 2}, {3, 81, 2}, {6, 86, 4}, {11, 85, 2}, {14, 81, 2}},
		{{0, 83, 2}, {3, 81, 2}, {6, 76, 8}},
	}
	for bar := range bars {
		c, root := chords[bar%4], roots[bar%4]
		calm := bar >= 24 && bar < 28
		gain := 0.24
		if calm || bar < 4 {
			gain = 0.17
		}
		for _, step := range []int{0, 3, 6, 10, 13} {
			for _, note := range c {
				s.note(stab, note+12, bar, step, 1.5, gain, float64(note%3-1)*0.3)
			}
		}
		if bar >= 4 && !calm {
			for _, step := range every(2, 4) {
				s.note(bass, root, bar, step, 1.8, 0.6, 0)
			}
			s.note(bass, root+12, bar, 15, 0.9, 0.35, 0)
		}
		if calm {
			for _, note := range c {
				s.note(pad, note, bar, 0, 16, 0.3, 0)
			}
		}
		if bar >= 12 {
			sound := synth(lead)
			if calm {
				sound = bell
			}
			s.melody(sound, bar, tune[bar%4], 0, 0.5, 0)
		}
		if bar >= 28 {
			s.melody(bell, bar, tune[bar%4], 12, 0.22, 0.3)
		}
		if calm {
			s.beat(bar, beat{hats: every(2, 4)}, 0.8)
			if bar == 27 {
				// A roll leads back into the beat.
				for i := range 16 {
					s.add(s.drums, snare(s.rng, true), bar, i, 0.25+float64(i)*0.04, 0)
				}
			}
			continue
		}
		b := beat{kicks: every(0, 4), hats: []int{2, 3, 6, 7, 10, 11, 14, 15}}
		if bar >= 4 {
			b.snares = []int{4, 12}
		}
		s.beat(bar, b, 0.78)
	}
	return s.save(dir, "victory-lap", "Victory Lap", master{room: 1.2, wet: 0.2, duck: 0.5})
}
