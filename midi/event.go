package midi

// EventKind orders simultaneous events. Lower runs first.
type EventKind int

const (
	EventNoteOff EventKind = iota
	EventNoteOn
	EventMeta
)

// TimedEvent is one MIDI track event at an absolute tick.
type TimedEvent struct {
	Tick    int
	Kind    EventKind
	Pitch   int // for note events
	Meta    []byte
	Channel int
	Velocity int
}