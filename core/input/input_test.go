package input

import "testing"

// TestWhole makes sure that slow movements add up instead of being lost.
func TestWhole(t *testing.T) {
	var rest float64
	var sum int32
	for range 10 {
		sum += whole(&rest, -0.25)
	}
	if sum != -2 || rest != -0.5 {
		t.Fatalf("moved %d with %v left, want -2 with -0.5 left", sum, rest)
	}
	if n := whole(new(float64), 1e300); n != 5000 {
		t.Fatalf("moved %d at once", n)
	}
}
