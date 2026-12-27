package midi

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// File encodes a Standard MIDI File (format 1).
type File struct {
	TicksPerQuarter int
	TempoBPM        int
	TimeSig         TimeSignature
	Title           string
	Tracks          []InstrumentTrack
}

type TimeSignature struct {
	Numerator   int
	Denominator int
}

type InstrumentTrack struct {
	Name    string
	Channel int
	Notes   []NoteInput
}

type NoteInput struct {
	Pitch    int
	Start    int
	Duration int
	Velocity int
}

// BuildEvents expands notes into note-on/off events and sorts them.
// At the same tick and pitch, note-off is ordered before note-on.
func BuildEvents(channel int, notes []NoteInput) []TimedEvent {
	events := make([]TimedEvent, 0, len(notes)*2)
	for _, n := range notes {
		events = append(events,
			TimedEvent{Tick: n.Start, Kind: EventNoteOn, Pitch: n.Pitch, Channel: channel, Velocity: n.Velocity},
			TimedEvent{Tick: n.Start + n.Duration, Kind: EventNoteOff, Pitch: n.Pitch, Channel: channel},
		)
	}
	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if a.Tick != b.Tick {
			return a.Tick < b.Tick
		}
		if a.Pitch != b.Pitch {
			return a.Pitch < b.Pitch
		}
		return a.Kind < b.Kind
	})
	return events
}

// Encode writes a complete SMF format-1 file.
func Encode(f File) ([]byte, error) {
	if f.TicksPerQuarter <= 0 {
		return nil, fmt.Errorf("ticks per quarter must be positive")
	}
	if f.TempoBPM <= 0 {
		return nil, fmt.Errorf("tempo must be positive")
	}
	if err := validateTimeSig(f.TimeSig); err != nil {
		return nil, err
	}
	if len(f.Tracks) == 0 {
		return nil, fmt.Errorf("at least one instrument track is required")
	}

	conductor, err := encodeConductorTrack(f)
	if err != nil {
		return nil, err
	}

	chunks := [][]byte{conductor}
	for _, tr := range f.Tracks {
		chunk, err := encodeInstrumentTrack(tr)
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}

	header := encodeHeader(1, len(chunks), uint16(f.TicksPerQuarter))

	var out []byte
	out = append(out, header...)
	for _, c := range chunks {
		out = append(out, c...)
	}
	return out, nil
}

func encodeHeader(format uint16, numTracks int, division uint16) []byte {
	var b [14]byte
	copy(b[0:4], "MThd")
	binary.BigEndian.PutUint32(b[4:8], 6)
	binary.BigEndian.PutUint16(b[8:10], format)
	binary.BigEndian.PutUint16(b[10:12], uint16(numTracks))
	binary.BigEndian.PutUint16(b[12:14], division)
	return b[:]
}

func encodeConductorTrack(f File) ([]byte, error) {
	var body []byte
	var err error

	if f.Title != "" {
		body, err = appendMetaText(body, 0, 0x03, f.Title)
		if err != nil {
			return nil, err
		}
	}

	usPerQuarter := 60_000_000 / f.TempoBPM
	body, err = appendTempo(body, 0, uint32(usPerQuarter))
	if err != nil {
		return nil, err
	}

	body, err = appendTimeSignature(body, 0, f.TimeSig)
	if err != nil {
		return nil, err
	}

	body, err = appendEndOfTrack(body, 0)
	if err != nil {
		return nil, err
	}
	return wrapTrack(body), nil
}

func encodeInstrumentTrack(tr InstrumentTrack) ([]byte, error) {
	events := BuildEvents(tr.Channel, tr.Notes)

	var body []byte
	var err error
	if tr.Name != "" {
		body, err = appendMetaText(body, 0, 0x03, tr.Name)
		if err != nil {
			return nil, err
		}
	}

	prevTick := 0
	for _, ev := range events {
		delta := ev.Tick - prevTick
		if delta < 0 {
			return nil, fmt.Errorf("events not in chronological order at tick %d", ev.Tick)
		}
		prevTick = ev.Tick

		switch ev.Kind {
		case EventNoteOn:
			body, err = appendStatus(body, uint32(delta), 0x90|byte(ev.Channel), byte(ev.Pitch), byte(ev.Velocity))
		case EventNoteOff:
			body, err = appendStatus(body, uint32(delta), 0x80|byte(ev.Channel), byte(ev.Pitch), 0)
		default:
			return nil, fmt.Errorf("unsupported event kind in instrument track")
		}
		if err != nil {
			return nil, err
		}
	}

	body, err = appendEndOfTrack(body, 0)
	if err != nil {
		return nil, err
	}
	return wrapTrack(body), nil
}

func wrapTrack(body []byte) []byte {
	var hdr [8]byte
	copy(hdr[0:4], "MTrk")
	binary.BigEndian.PutUint32(hdr[4:8], uint32(len(body)))
	return append(hdr[:], body...)
}

func appendDelta(buf []byte, delta uint32) ([]byte, error) {
	return WriteVLQ(buf, delta)
}

func appendMetaText(buf []byte, delta uint32, metaType byte, text string) ([]byte, error) {
	buf, err := appendDelta(buf, delta)
	if err != nil {
		return nil, err
	}
	buf = append(buf, 0xFF, metaType)
	txt := []byte(text)
	if len(txt) > 255 {
		return nil, fmt.Errorf("meta text too long (%d bytes)", len(txt))
	}
	buf = append(buf, byte(len(txt)))
	buf = append(buf, txt...)
	return buf, nil
}

func appendTempo(buf []byte, delta uint32, usPerQuarter uint32) ([]byte, error) {
	buf, err := appendDelta(buf, delta)
	if err != nil {
		return nil, err
	}
	buf = append(buf, 0xFF, 0x51, 0x03)
	buf = append(buf, byte(usPerQuarter>>16), byte(usPerQuarter>>8), byte(usPerQuarter))
	return buf, nil
}

func appendTimeSignature(buf []byte, delta uint32, ts TimeSignature) ([]byte, error) {
	buf, err := appendDelta(buf, delta)
	if err != nil {
		return nil, err
	}
	dd := denomPower(ts.Denominator)
	const clocksPerClick = 24
	const thirtySecondsPerQuarter = 8
	buf = append(buf, 0xFF, 0x58, 0x04,
		byte(ts.Numerator), dd, clocksPerClick, thirtySecondsPerQuarter)
	return buf, nil
}

func appendEndOfTrack(buf []byte, delta uint32) ([]byte, error) {
	buf, err := appendDelta(buf, delta)
	if err != nil {
		return nil, err
	}
	buf = append(buf, 0xFF, 0x2F, 0x00)
	return buf, nil
}

func appendStatus(buf []byte, delta uint32, status byte, data ...byte) ([]byte, error) {
	buf, err := appendDelta(buf, delta)
	if err != nil {
		return nil, err
	}
	buf = append(buf, status)
	buf = append(buf, data...)
	return buf, nil
}

func denomPower(d int) byte {
	if d < 1 {
		return 0
	}
	n := 0
	for x := d; x > 1; x >>= 1 {
		n++
	}
	return byte(n)
}

func validateTimeSig(ts TimeSignature) error {
	if ts.Numerator <= 0 || ts.Numerator > 255 {
		return fmt.Errorf("invalid time signature numerator %d", ts.Numerator)
	}
	if ts.Denominator < 1 {
		return fmt.Errorf("invalid time signature denominator %d", ts.Denominator)
	}
	d := ts.Denominator
	for d > 1 {
		if d&1 != 0 {
			return fmt.Errorf("time signature denominator must be power of two")
		}
		d >>= 1
	}
	return nil
}