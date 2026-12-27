package midi

import (
	"testing"
)

func TestWriteReadVLQ(t *testing.T) {
	cases := []uint32{0, 1, 127, 128, 16384, 0x0FFFFFFF}
	for _, want := range cases {
		buf, err := WriteVLQ(nil, want)
		if err != nil {
			t.Fatalf("encode %d: %v", want, err)
		}
		got, n, err := ReadVLQ(buf)
		if err != nil {
			t.Fatalf("decode %d: %v", want, err)
		}
		if n != len(buf) {
			t.Fatalf("consumed %d, want %d", n, len(buf))
		}
		if got != want {
			t.Fatalf("round-trip %d got %d", want, got)
		}
	}
}

func TestWriteVLQOutOfRange(t *testing.T) {
	_, err := WriteVLQ(nil, 0x10000000)
	if err == nil {
		t.Fatal("expected error")
	}
}