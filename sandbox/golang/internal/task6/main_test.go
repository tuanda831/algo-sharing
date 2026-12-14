package task6

import "testing"

func TestSolution(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "Should return 2",
			input:    "abaaba",
			expected: 2,
		},
		{
			name:     "Should return 5",
			input:    "zyzyzyz",
			expected: 5,
		},
		{
			name:     "Should return 3",
			input:    "aabbbabaaa",
			expected: 3,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Solution(tc.input)
			if result != tc.expected {
				t.Fatalf("Expected %d but got %d", tc.expected, result)
			}
		})
	}
}
