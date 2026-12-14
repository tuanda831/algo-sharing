package potholes

// Solution returns the minimum number of patches required to repair all potholes.
//
// Each patch covers 3 consecutive segments [K, K+1, K+2]. We use a greedy
// approach: scan left-to-right; when we find a pothole at index K, we place a
// patch covering K..K+2 and skip past the patched region (i += 3). Good
// segments are simply skipped (i++).
//
// This is optimal because we always handle the earliest uncovered pothole and
// extend coverage as far forward as possible, so each patch covers exactly one
// new pothole.
//
// Time complexity:  O(N)
// Space complexity: O(1)
func Solution(S string) int {
	n := len(S)
	patches := 0
	i := 0

	for i < n {
		if S[i] == 'X' {
			patches++ // patch covers [i, i+1, i+2]
			i += 3    // skip past the patched region
		} else {
			i++ // good segment, move forward
		}
	}

	return patches
}