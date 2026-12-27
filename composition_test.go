package main

import (
	"strings"
	"testing"
)

func TestValidateComposition(t *testing.T) {
	c := Composition{
		Title:           "OK",
		Tempo:           55,
		TimeSignature:   TimeSignature{Numerator: 4, Denominator: 4},
		TicksPerQuarter: 480,
		Tracks: []Track{{
			Name: "Guitar", Channel: 0,
			Notes: []Note{{Pitch: 50, Start: 0, Duration: 100, Velocity: 96}},
		}},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsBadVelocity(t *testing.T) {
	c := validComposition()
	c.Tracks[0].Notes[0].Velocity = 0
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "velocity") {
		t.Fatalf("want velocity error, got %v", err)
	}
}

func TestValidateRejectsBadDenominator(t *testing.T) {
	c := validComposition()
	c.TimeSignature.Denominator = 3
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "denominator") {
		t.Fatalf("want denominator error, got %v", err)
	}
}

func TestDecodeCompositionUnknownField(t *testing.T) {
	_, err := DecodeComposition(strings.NewReader(`{"title":"x","tempo":120,"time_signature":{"numerator":4,"denominator":4},"ticks_per_quarter":480,"tracks":[{"name":"t","channel":0,"notes":[]}],"extra":1}`))
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
}

func validComposition() Composition {
	return Composition{
		Title:           "Test",
		Tempo:           120,
		TimeSignature:   TimeSignature{Numerator: 4, Denominator: 4},
		TicksPerQuarter: 480,
		Tracks: []Track{{
			Name: "T", Channel: 0,
			Notes: []Note{{Pitch: 60, Start: 0, Duration: 10, Velocity: 64}},
		}},
	}
}