package midi

import "testing"

func TestBuildEventsNoteOffBeforeNoteOnSameTick(t *testing.T) {
	// Note A ends when note B starts on the same pitch.
	notes := []NoteInput{
		{Pitch: 60, Start: 0, Duration: 100, Velocity: 80},
		{Pitch: 60, Start: 100, Duration: 50, Velocity: 90},
	}
	events := BuildEvents(0, notes)

	var at100 []TimedEvent
	for _, ev := range events {
		if ev.Tick == 100 && ev.Pitch == 60 {
			at100 = append(at100, ev)
		}
	}
	if len(at100) != 2 {
		t.Fatalf("want 2 events at tick 100, got %d", len(at100))
	}
	if at100[0].Kind != EventNoteOff || at100[1].Kind != EventNoteOn {
		t.Fatalf("order at tick 100: got %v then %v, want note-off then note-on", at100[0].Kind, at100[1].Kind)
	}
}

func TestBuildEventsChronological(t *testing.T) {
	notes := []NoteInput{
		{Pitch: 50, Start: 10, Duration: 5, Velocity: 96},
		{Pitch: 61, Start: 0, Duration: 8, Velocity: 96},
	}
	events := BuildEvents(0, notes)
	prev := -1
	for _, ev := range events {
		if ev.Tick < prev {
			t.Fatalf("events out of order: %d after %d", ev.Tick, prev)
		}
		prev = ev.Tick
	}
}