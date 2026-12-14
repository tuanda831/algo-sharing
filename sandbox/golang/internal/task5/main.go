package task5

func Solution(A []int) int {
	count := make(map[int]int)

	// Count the occurrences of each integer in the array
	for _, num := range A {
		count[num]++
	}

	totalCost := 0

	// Iterate through the count map to calculate the total cost
	for num, freq := range count {
		// If the frequency is greater than the number, remove all elements
		if freq >= num {
			totalCost += freq - num
			continue
		}

		if freq > num/2 {
			// If the frequency is more than half of the number, add the missing elements
			totalCost += num - freq
		} else {
			// If the frequency is less than or equal to half of the number, remove all elements
			totalCost += freq
		}
	}

	return totalCost
}
