package img

import (
	"image"
	"testing"
)

func TestDecodedSizeIsCappedByBudget(t *testing.T) {
	s := NewWithMemory(4, 100<<20)
	if got := s.decodedSize(image.Config{Width: 1000, Height: 1000}); got != 4_000_000 {
		t.Fatalf("1 MP image: %d bytes", got)
	}
	// Larger than the whole budget: runs alone instead of blocking forever.
	if got := s.decodedSize(image.Config{Width: 10000, Height: 10000}); got != 100<<20 {
		t.Fatalf("huge image weight %d, want the whole budget", got)
	}
	if NewWithMemory(1, 0).budget != DefaultMemoryBudget {
		t.Fatal("zero budget should use the default")
	}
}
