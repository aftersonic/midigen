package midi

import (
	"encoding/binary"
	"testing"
)

func TestEncodeFormat1Header(t *testing.T) {
	data, err := Encode(File{
		TicksPerQuarter: 480,
		TempoBPM:        120,
		TimeSig:         TimeSignature{Numerator: 4, Denominator: 4},
		Title:           "Test",
		Tracks: []InstrumentTrack{{
			Name:    "Piano",
			Channel: 0,
			Notes:   []NoteInput{{Pitch: 60, Start: 0, Duration: 480, Velocity: 100}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	pf, err := ParseFile(data)
	if err != nil {
		t.Fatal(err)
	}
	if pf.Format != 1 {
		t.Fatalf("format %d, want 1", pf.Format)
	}
	if pf.NumTracks != 2 {
		t.Fatalf("tracks %d, want 2 (conductor + instrument)", pf.NumTracks)
	}
	if pf.Division != 480 {
		t.Fatalf("division %d, want 480", pf.Division)
	}
}

func TestEncodeTempoMetaEvent(t *testing.T) {
	data, err := Encode(minimalFile(55))
	if err != nil {
		t.Fatal(err)
	}
	pf, _ := ParseFile(data)
	_, events, err := DecodeTrackEvents(pf.TrackBodies[0])
	if err != nil {
		t.Fatal(err)
	}
	var tempo []byte
	for _, ev := range events {
		if ev.MetaType != nil && *ev.MetaType == 0x51 {
			tempo = ev.MetaData
		}
	}
	if len(tempo) != 3 {
		t.Fatalf("tempo meta len %d", len(tempo))
	}
	us := uint32(tempo[0])<<16 | uint32(tempo[1])<<8 | uint32(tempo[2])
	want := uint32(60_000_000 / 55)
	if us != want {
		t.Fatalf("tempo us %d, want %d", us, want)
	}
}

func TestEncodeTimeSignature(t *testing.T) {
	data, err := Encode(minimalFile(120))
	if err != nil {
		t.Fatal(err)
	}
	pf, _ := ParseFile(data)
	_, events, err := DecodeTrackEvents(pf.TrackBodies[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range events {
		if ev.MetaType != nil && *ev.MetaType == 0x58 {
			if len(ev.MetaData) != 4 || ev.MetaData[0] != 4 || ev.MetaData[1] != 2 {
				t.Fatalf("unexpected time signature bytes %v", ev.MetaData)
			}
			return
		}
	}
	t.Fatal("missing time signature meta event")
}

func TestEncodeNoteOnOffDeltas(t *testing.T) {
	f := File{
		TicksPerQuarter: 480,
		TempoBPM:        120,
		TimeSig:         TimeSignature{Numerator: 4, Denominator: 4},
		Title:           "Timing",
		Tracks: []InstrumentTrack{{
			Channel: 0,
			Notes: []NoteInput{
				{Pitch: 50, Start: 0, Duration: 132, Velocity: 96},
				{Pitch: 61, Start: 160, Duration: 132, Velocity: 96},
			},
		}},
	}
	data, err := Encode(f)
	if err != nil {
		t.Fatal(err)
	}
	pf, err := ParseFile(data)
	if err != nil {
		t.Fatal(err)
	}
	_, events, err := DecodeTrackEvents(pf.TrackBodies[1])
	if err != nil {
		t.Fatal(err)
	}

	var noteOns int
	var deltas []uint32
	for _, ev := range events {
		if ev.Status != nil && *ev.Status&0xF0 == 0x90 {
			noteOns++
			deltas = append(deltas, ev.Delta)
		}
	}
	if noteOns != 2 {
		t.Fatalf("note-ons %d, want 2", noteOns)
	}
	if deltas[0] != 0 || deltas[1] != 28 {
		t.Fatalf("note-on deltas %v, want [0, 28] (160-132)", deltas)
	}
}

func TestEncodeEndsWithEndOfTrack(t *testing.T) {
	data, err := Encode(minimalFile(120))
	if err != nil {
		t.Fatal(err)
	}
	pf, _ := ParseFile(data)
	for i, body := range pf.TrackBodies {
		_, events, err := DecodeTrackEvents(body)
		if err != nil {
			t.Fatalf("track %d: %v", i, err)
		}
		last := events[len(events)-1]
		if last.MetaType == nil || *last.MetaType != 0x2F {
			t.Fatalf("track %d missing end-of-track", i)
		}
	}
}

func minimalFile(bpm int) File {
	return File{
		TicksPerQuarter: 480,
		TempoBPM:        bpm,
		TimeSig:         TimeSignature{Numerator: 4, Denominator: 4},
		Title:           "Minimal",
		Tracks: []InstrumentTrack{{
			Channel: 0,
			Notes:   []NoteInput{{Pitch: 60, Start: 0, Duration: 10, Velocity: 64}},
		}},
	}
}

func TestMThdBigEndianLength(t *testing.T) {
	data, _ := Encode(minimalFile(120))
	got := binary.BigEndian.Uint32(data[4:8])
	if got != 6 {
		t.Fatalf("header length %d", got)
	}
}