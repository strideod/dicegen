package dice

import "testing"

func TestRollRange(t *testing.T) {
	v, err := Roll()
	if err != nil {
		t.Fatalf("Roll() error: %v", err)
	}
	if v < 1 || v > 6 {
		t.Fatalf("got %d, want 1..6", v)
	}

	t.Logf("got %d, within range 1..6", v)
}

// Distribution test: roll 1,000,000 times and ensure each face appears
// roughly the same number of times.
func TestRollDistribution(t *testing.T) {
	const trials = 1_000_000
	counts := make(map[int]int)

	for i := 0; i < trials; i++ {
		v, err := Roll()
		if err != nil {
			t.Fatalf("Roll() error: %v", err)
		}
		if v < 1 || v > 6 {
			t.Fatalf("Roll() = %d, want 1..6", v)
		}
		counts[v]++
	}

	// Every side should appear at least once
	for side := 1; side <= 6; side++ {
		if counts[side] == 0 {
			t.Fatalf("side %d never appeared in %d trials", side, trials)
		}
		t.Logf("side %d appeard %d times", side, counts[side])
	}

	expected := trials / 6
	tolerance := expected / 10

	for side := 1; side <= 6; side++ {
		diff := counts[side] - expected
		if diff < 0 {
			diff = -diff
		}
		if diff > tolerance {
			t.Fatalf("side %d is too far off: got %d, epected -%d ±%d",
				side, counts[side], expected, tolerance)
		}
	}
}
