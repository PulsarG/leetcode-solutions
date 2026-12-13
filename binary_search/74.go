// https://leetcode.com/problems/search-a-2d-matrix/description/?envType=problem-list-v2&envId=binary-search

package main

import "fmt"

func main() {
	fmt.Println(run())
}

func run() bool {
	n := [][]int{
		{1, 3, 5, 7},
		{10, 11, 16, 20},
		{23, 30, 34, 60},
	}

	t := 61

	sN, eN, m := 0, len(n)-1, 0

	for sN <= eN {
		m = (sN + eN) / 2
		if n[m][0] > t {
			eN = m - 1
		} else if n[m][len(n[0])-1] < t {
			sN = m + 1
		} else {
			break
		}
	}
	fmt.Println(m)
	s, e := 0, len(n[0])-1
	for s <= e {
		i := (s + e) / 2
		fmt.Println(i)
		if n[m][i] > t {
			e = i - 1
		} else if n[m][i] < t {
			s = i + 1
		} else {
			return true
		}
	}
	return false
}
