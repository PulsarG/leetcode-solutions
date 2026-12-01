// https://leetcode.com/problems/sqrtx/description/

package main

import "fmt"

func main() {
	fmt.Println(run())
}

func run() []int {
	n := []int{5, 7, 7, 8, 8, 10}
	t := 8
	if len(n) == 0 {
		return []int{-1, -1}
	}
	left := bSearch(n, t, true)
	right := bSearch(n, t, false)

	return []int{left, right}
}

func bSearch(n []int, t int, f bool) int {
	l, r := 0, len(n)-1
	i := -1
	for l <= r {
		x := (l + r) / 2
		fmt.Println(x)
		fmt.Println(n[x])
		if n[x] < t {
			l = x + 1
		} else if n[x] > t {
			r = x - 1
		} else {
			i = x
			if f {
				r = x - 1
			} else {
				l = x + 1
			}
		}
	}
	return i
}
