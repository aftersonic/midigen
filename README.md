# midigen

`midigen` converts a human-readable JSON composition into a Standard MIDI File (`.mid`). It does not compose music. You supply notes, timing, and metadata in JSON and get a file you can import into a DAW or editor such as [Draw.Audio](https://draw.audio).

## Build

```bash
go build -o midigen .
```

## CLI

```bash
go run . -input examples/demo.json -output examples/demo.mid
# or
./midigen -input examples/demo.json -output examples/demo.mid
```

| Flag | Description |
|------|-------------|
| `-input` | Path to composition JSON (required) |
| `-output` | Path for the generated `.mid` file (required) |

## JSON format

```json
{
  "title": "Example - C Major Arpeggio",
  "tempo": 96,
  "time_signature": {
    "numerator": 4,
    "denominator": 4
  },
  "ticks_per_quarter": 480,
  "tracks": [
    {
      "name": "Example Lead",
      "channel": 0,
      "notes": [
        {
          "pitch": 50,
          "start": 0,
          "duration": 132,
          "velocity": 96
        }
      ]
    }
  ]
}
```

### Fields

| Field | Meaning |
|-------|---------|
| `title` | Sequence name (conductor track meta event) |
| `tempo` | Beats per minute (BPM), integer |
| `time_signature.numerator` | Beats per bar (e.g. 4) |
| `time_signature.denominator` | Beat unit as a power of two (4 = quarter note) |
| `ticks_per_quarter` | MIDI ticks per quarter note (TPQ / division), often 480 |
| `tracks[].name` | Track name meta event |
| `tracks[].channel` | MIDI channel 0–15 |
| `notes[].pitch` | MIDI note number 0–127 (60 = middle C) |
| `notes[].start` | Note start in **ticks** from the beginning |
| `notes[].duration` | Note length in **ticks** |
| `notes[].velocity` | Note-on velocity 1–127 |

### Timing

All note times are in **MIDI ticks**, not seconds. One quarter note at the given `ticks_per_quarter` equals that many ticks. Real-time length depends on `tempo`:

\[
\text{seconds per tick} = \frac{60}{\text{tempo} \times \text{ticks\_per\_quarter}}
\]

Example at 55 BPM and 480 TPQ: one quarter note ≈ 1.09 s, so 480 ticks ≈ 1.09 s.

### MIDI pitch reference

MIDI pitch is an integer 0–127. Middle C is **60**. Each step is one semitone:

| Pitch | Note |
|------:|------|
| 48 | C3 |
| 50 | D3 |
| 57 | A3 |
| 61 | C#4 |
| 60 | C4 (middle C) |

## Output file

Generated files are **SMF Format 1**:

1. **Conductor track** — sequence title, tempo (`FF 51`), time signature (`FF 58`), end of track.
2. **One track per JSON track** — track name, note on/off events, end of track.

Note-off is emitted before note-on when two events share the same tick and pitch (for example, a tied retrigger).

## Library

The encoder lives in `midi/` and uses only the Go standard library. No third-party MIDI packages.

## Tests

```bash
go test ./...
```

## Repository layout

| Path | Git |
|------|-----|
| `examples/` | **Tracked** — generic demo JSON/MIDI for new users |
| `work/` | **Not tracked** — your compositions and exports (see `work/README.md`) |
| `*.mid` elsewhere | Ignored by default |

Copy `examples/demo.json` into `work/` when you start a real piece. Point `-input` and `-output` at paths under `work/` so nothing personal is staged for commit.

## Examples

See [`examples/README.md`](examples/README.md). Regenerate the demo MIDI with:

```bash
go run . -input examples/demo.json -output examples/demo.mid
```