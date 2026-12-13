// https://leetcode.com/problems/find-peak-element/description/?envType=problem-list-v2&envId=binary-search

package main

import "fmt"

func main() {
	fmt.Println(run())
}

func run() int {
	n := []int{1, 2, 1, 3, 5, 6, 7}
	s, l := 0, len(n)-1

	for s < l {
		m := (s + l) / 2
		if n[m] < n[m+1] {
			s = m + 1
		} else {
			l = m
		}
	}
	return s
}
