package task5

import "testing"

func TestSolution(t *testing.T) {
	testCases := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "Should return 3",
			input:    []int{1, 1, 3, 4, 4, 4},
			expected: 3,
		},
		{
			name:     "Should return 4",
			input:    []int{1, 2, 2, 2, 5, 5, 5, 8},
			expected: 4,
		},
		{
			name:     "Should return 5",
			input:    []int{1, 1, 1, 1, 3, 3, 4, 4, 4, 4, 4},
			expected: 5,
		},
		{
			name:     "Should return 3",
			input:    []int{10, 10, 10},
			expected: 3,
		},
	}

	for _, v := range testCases {
		t.Run(v.name, func(t *testing.T) {
			result := Solution(v.input)
			if result != v.expected {
				t.Fatalf("Expected %v but got %v", v.expected, result)
			}
		})
	}
}