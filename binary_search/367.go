// https://leetcode.com/problems/sqrtx/description/

package main

import "fmt"

func main() {
	fmt.Println(run())
}

func run() bool {
	n := 100000000001
	l, r, c := 1, n, 0
	for i := range 33 {
		i = i
		x := (l + r) / 2
		y := x * x
		if c == x {
			return false
		} else if y < n {
			l = x
		} else if y > n {
			r = x
		} else {
			return true
		}
		c = x
	}
	return false
}
