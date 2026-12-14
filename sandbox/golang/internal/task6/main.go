package task6

func Solution(S string) int {
	n := len(S)
	for length := 1; length <= n; length++ {
		counts := make(map[string]int)
		for i := 0; i <= n-length; i++ {
			sub := S[i : i+length]
			counts[sub]++
		}
		for _, count := range counts {
			if count == 1 {
				return length
			}
		}
	}
	return n
}
