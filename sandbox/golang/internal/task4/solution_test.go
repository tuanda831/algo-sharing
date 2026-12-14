package potholes

import "testing"

func TestSolution(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"example1", ".X..X", 2},
		{"example2", "X.XXXXX.X", 3},
		{"example3", "XX.XXX", 2},
		{"example4", "XXXX", 2},
		{"no_potholes", "......", 0},
		{"single_pothole", "..X..", 1},
		{"all_potholes", "XXXXX", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Solution(tt.s); got != tt.want {
				t.Errorf("Solution(%q) = %d; want %d", tt.s, got, tt.want)
			}
		})
	}
}