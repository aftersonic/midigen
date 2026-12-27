package midi

import (
	"encoding/binary"
	"fmt"
)

// ParsedFile is a minimal SMF parse result for tests.
type ParsedFile struct {
	Format      uint16
	NumTracks   uint16
	Division    uint16
	TrackBodies [][]byte
}

// ParseFile reads a Standard MIDI File from raw bytes.
func ParseFile(data []byte) (ParsedFile, error) {
	if len(data) < 14 {
		return ParsedFile{}, fmt.Errorf("file too short")
	}
	if string(data[0:4]) != "MThd" {
		return ParsedFile{}, fmt.Errorf("missing MThd header")
	}
	hdrLen := binary.BigEndian.Uint32(data[4:8])
	if hdrLen != 6 {
		return ParsedFile{}, fmt.Errorf("unexpected header length %d", hdrLen)
	}
	pf := ParsedFile{
		Format:    binary.BigEndian.Uint16(data[8:10]),
		NumTracks: binary.BigEndian.Uint16(data[10:12]),
		Division:  binary.BigEndian.Uint16(data[12:14]),
	}
	off := 14
	for i := 0; i < int(pf.NumTracks); i++ {
		if off+8 > len(data) {
			return ParsedFile{}, fmt.Errorf("truncated track header")
		}
		if string(data[off:off+4]) != "MTrk" {
			return ParsedFile{}, fmt.Errorf("expected MTrk at offset %d", off)
		}
		trackLen := int(binary.BigEndian.Uint32(data[off+4 : off+8]))
		off += 8
		if off+trackLen > len(data) {
			return ParsedFile{}, fmt.Errorf("truncated track %d", i)
		}
		body := make([]byte, trackLen)
		copy(body, data[off:off+trackLen])
		pf.TrackBodies = append(pf.TrackBodies, body)
		off += trackLen
	}
	if off != len(data) {
		return ParsedFile{}, fmt.Errorf("trailing data after last track")
	}
	return pf, nil
}

// TrackEvent records one decoded event for assertions.
type TrackEvent struct {
	Delta      uint32
	Status     *byte
	MetaType   *byte
	MetaData   []byte
	NotePitch  *byte
	NoteVel    *byte
}

// DecodeTrackEvents walks a track body into absolute ticks and events.
func DecodeTrackEvents(body []byte) (int, []TrackEvent, error) {
	var events []TrackEvent
	tick := 0
	i := 0
	for i < len(body) {
		delta, n, err := ReadVLQ(body[i:])
		if err != nil {
			return 0, nil, err
		}
		i += n
		tick += int(delta)

		var ev TrackEvent
		ev.Delta = delta

		if i >= len(body) {
			return 0, nil, fmt.Errorf("truncated status byte")
		}
		b := body[i]
		if b == 0xFF {
			if i+2 >= len(body) {
				return 0, nil, fmt.Errorf("truncated meta event")
			}
			metaType := body[i+1]
			metaLen := int(body[i+2])
			i += 3
			if i+metaLen > len(body) {
				return 0, nil, fmt.Errorf("truncated meta data")
			}
			metaData := make([]byte, metaLen)
			copy(metaData, body[i:i+metaLen])
			i += metaLen
			ev.MetaType = &metaType
			ev.MetaData = metaData
		} else {
			status := b
			ev.Status = &status
			i++
			if status&0xF0 == 0x90 || status&0xF0 == 0x80 {
				if i+1 >= len(body) {
					return 0, nil, fmt.Errorf("truncated note event")
				}
				pitch := body[i]
				vel := body[i+1]
				i += 2
				ev.NotePitch = &pitch
				ev.NoteVel = &vel
			} else {
				return 0, nil, fmt.Errorf("unsupported status 0x%02x", status)
			}
		}
		events = append(events, ev)
		_ = tick
		if ev.MetaType != nil && *ev.MetaType == 0x2F {
			break
		}
	}
	return tick, events, nil
}