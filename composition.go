package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Composition is the JSON input specification for a MIDI file.
type Composition struct {
	Title           string         `json:"title"`
	Tempo           int            `json:"tempo"`
	TimeSignature   TimeSignature  `json:"time_signature"`
	TicksPerQuarter int            `json:"ticks_per_quarter"`
	Tracks          []Track        `json:"tracks"`
}

type TimeSignature struct {
	Numerator   int `json:"numerator"`
	Denominator int `json:"denominator"`
}

type Track struct {
	Name    string `json:"name"`
	Channel int    `json:"channel"`
	Notes   []Note `json:"notes"`
}

type Note struct {
	Pitch    int `json:"pitch"`
	Start    int `json:"start"`
	Duration int `json:"duration"`
	Velocity int `json:"velocity"`
}

func LoadComposition(path string) (Composition, error) {
	f, err := os.Open(path)
	if err != nil {
		return Composition{}, fmt.Errorf("open input: %w", err)
	}
	defer f.Close()
	return DecodeComposition(f)
}

func DecodeComposition(r io.Reader) (Composition, error) {
	var c Composition
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Composition{}, fmt.Errorf("decode JSON: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return Composition{}, fmt.Errorf("decode JSON: trailing data after first object")
		}
		return Composition{}, fmt.Errorf("decode JSON: %w", err)
	}
	if err := c.Validate(); err != nil {
		return Composition{}, err
	}
	return c, nil
}

func (c *Composition) Validate() error {
	if c.Title == "" {
		return fmt.Errorf("title is required")
	}
	if c.Tempo <= 0 || c.Tempo > 1000 {
		return fmt.Errorf("tempo must be between 1 and 1000 BPM, got %d", c.Tempo)
	}
	if err := c.TimeSignature.Validate(); err != nil {
		return err
	}
	if c.TicksPerQuarter <= 0 || c.TicksPerQuarter > 0x7FFF {
		return fmt.Errorf("ticks_per_quarter must be between 1 and 32767, got %d", c.TicksPerQuarter)
	}
	if len(c.Tracks) == 0 {
		return fmt.Errorf("at least one track is required")
	}
	for i := range c.Tracks {
		if err := c.Tracks[i].Validate(i); err != nil {
			return err
		}
	}
	return nil
}

func (ts TimeSignature) Validate() error {
	if ts.Numerator <= 0 || ts.Numerator > 255 {
		return fmt.Errorf("time_signature.numerator must be 1-255, got %d", ts.Numerator)
	}
	if ts.Denominator <= 0 {
		return fmt.Errorf("time_signature.denominator must be positive, got %d", ts.Denominator)
	}
	d := ts.Denominator
	for d > 1 {
		if d&1 != 0 {
			return fmt.Errorf("time_signature.denominator must be a power of two, got %d", ts.Denominator)
		}
		d >>= 1
	}
	return nil
}

func (t *Track) Validate(index int) error {
	prefix := fmt.Sprintf("tracks[%d]", index)
	if t.Channel < 0 || t.Channel > 15 {
		return fmt.Errorf("%s.channel must be 0-15, got %d", prefix, t.Channel)
	}
	for j := range t.Notes {
		if err := t.Notes[j].Validate(prefix, j); err != nil {
			return err
		}
	}
	return nil
}

func (n *Note) Validate(trackPrefix string, index int) error {
	prefix := fmt.Sprintf("%s.notes[%d]", trackPrefix, index)
	if n.Pitch < 0 || n.Pitch > 127 {
		return fmt.Errorf("%s.pitch must be 0-127, got %d", prefix, n.Pitch)
	}
	if n.Start < 0 {
		return fmt.Errorf("%s.start must be >= 0, got %d", prefix, n.Start)
	}
	if n.Duration <= 0 {
		return fmt.Errorf("%s.duration must be > 0, got %d", prefix, n.Duration)
	}
	if n.Velocity < 1 || n.Velocity > 127 {
		return fmt.Errorf("%s.velocity must be 1-127, got %d", prefix, n.Velocity)
	}
	return nil
}