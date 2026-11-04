// https://leetcode.com/problems/first-bad-version/description/?envType=problem-list-v2&envId=binary-search

func firstBadVersion(n int) int {
	if n == 0 {
		return 0
	} else if n == 1 {
		return 1
	}
	st, end := 0, n

	for i := 0; i < n; i++ {
		if isBadVersion(st) {
			return st
		}
		x := (end + st) / 2
		if !isBadVersion(x) {
			st = x + 1
		} else {
			end = x - 1
		}
	}
	return 1
}
