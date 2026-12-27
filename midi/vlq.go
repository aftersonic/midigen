package midi

import "fmt"

// WriteVLQ encodes a non-negative integer as a MIDI variable-length quantity.
func WriteVLQ(buf []byte, value uint32) ([]byte, error) {
	if value > 0x0FFFFFFF {
		return buf, fmt.Errorf("vlq value out of range: %d", value)
	}
	var bytes [5]byte
	n := 0
	bytes[n] = byte(value & 0x7F)
	n++
	v := value >> 7
	for v > 0 {
		bytes[n] = byte(v&0x7F) | 0x80
		n++
		v >>= 7
	}
	for i := n - 1; i >= 0; i-- {
		buf = append(buf, bytes[i])
	}
	return buf, nil
}

// ReadVLQ decodes one VLQ from data, returning value and bytes consumed.
func ReadVLQ(data []byte) (uint32, int, error) {
	var value uint32
	for i, b := range data {
		if i >= 4 {
			return 0, 0, fmt.Errorf("vlq too long")
		}
		value = (value << 7) | uint32(b&0x7F)
		if b&0x80 == 0 {
			return value, i + 1, nil
		}
	}
	return 0, 0, fmt.Errorf("truncated vlq")
}