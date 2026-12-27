package main

import "github.com/aftersonic/midigen/midi"

func CompositionToMIDI(c Composition) midi.File {
	tracks := make([]midi.InstrumentTrack, 0, len(c.Tracks))
	for _, t := range c.Tracks {
		notes := make([]midi.NoteInput, 0, len(t.Notes))
		for _, n := range t.Notes {
			notes = append(notes, midi.NoteInput{
				Pitch:    n.Pitch,
				Start:    n.Start,
				Duration: n.Duration,
				Velocity: n.Velocity,
			})
		}
		tracks = append(tracks, midi.InstrumentTrack{
			Name:    t.Name,
			Channel: t.Channel,
			Notes:   notes,
		})
	}
	return midi.File{
		TicksPerQuarter: c.TicksPerQuarter,
		TempoBPM:        c.Tempo,
		TimeSig: midi.TimeSignature{
			Numerator:   c.TimeSignature.Numerator,
			Denominator: c.TimeSignature.Denominator,
		},
		Title:  c.Title,
		Tracks: tracks,
	}
}