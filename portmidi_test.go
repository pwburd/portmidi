package portmidi

import (
	"errors"
	"testing"
)

func TestChannelMask(t *testing.T) {
	got := ChannelMask(1, 2, 10)
	want := (1 << 1) | (1 << 2) | (1 << 10)
	if got != want {
		t.Fatalf("ChannelMask(1, 2, 10) = %d, want %d", got, want)
	}
}

func TestStreamSafeNoops(t *testing.T) {
	var s Stream
	if err := s.Close(); err != nil {
		t.Fatalf("Close on nil stream returned error: %v", err)
	}
	if err := s.Write(nil); err != nil {
		t.Fatalf("Write with no events returned error: %v", err)
	}
	if err := s.WriteSysExBytes(0, nil); !errors.Is(err, ErrEmptySysEx) {
		t.Fatalf("WriteSysExBytes with empty message returned %v, want %v", err, ErrEmptySysEx)
	}
}
