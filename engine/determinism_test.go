package engine

import "testing"

// Step 2 tests: determinism primitives.

func TestNewRNGSameSeedIdenticalStream(t *testing.T) {
	a := newRNG(42)
	b := newRNG(42)
	for i := 0; i < 100; i++ {
		if a.Int63() != b.Int63() {
			t.Fatalf("stream position %d diverged for the same seed", i)
		}
	}
}

func TestNewRNGDifferentSeedsDiverge(t *testing.T) {
	a := newRNG(1)
	b := newRNG(2)
	diverged := false
	for i := 0; i < 10; i++ {
		if a.Int63() != b.Int63() {
			diverged = true
			break
		}
	}
	if !diverged {
		t.Fatal("different seeds never produced different values")
	}
}

func TestDeriveSeedIsPure(t *testing.T) {
	// Same inputs -> same output (purity: no global state, no timing).
	if deriveSeed(7, 1, 2, 3) != deriveSeed(7, 1, 2, 3) {
		t.Fatal("deriveSeed is not pure")
	}
	// Each input component must affect the derived stream seed.
	base := deriveSeed(7, 1, 2, 3)
	if deriveSeed(8, 1, 2, 3) == base {
		t.Fatal("deriveSeed ignores worldSeed")
	}
	if deriveSeed(7, 2, 2, 3) == base {
		t.Fatal("deriveSeed ignores day")
	}
	if deriveSeed(7, 1, 3, 3) == base {
		t.Fatal("deriveSeed ignores phase")
	}
	if deriveSeed(7, 1, 2, 4) == base {
		t.Fatal("deriveSeed ignores partition")
	}
}

func TestDayAdvanceIsExactlyPlusOne(t *testing.T) {
	d := Day(0)
	for want := Day(1); want <= 10; want++ {
		d = d.Advance()
		if d != want {
			t.Fatalf("Advance() produced %d, want %d", d, want)
		}
	}
}
