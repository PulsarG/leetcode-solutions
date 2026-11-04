// https://leetcode.com/problems/sqrtx/description/

package main

import "fmt"

func main() {
	fmt.Println(run())
}

func run() int {
	n := 2147395599
	if n == 0 {
		return 0
	} else if n < 4 {
		return 1
	}
	st, end, x := 2, n, 0

	for i := 0; i < n; i++ {
		x = (end + st) / 2
		y := x * x
		if y == n {
			return x
		} else if y > n {
			end = x - 1
		} else if y < n && (x+1)*(x+1) > n {
			return x
		} else {
			st = x + 1
		}
	}
	return x
}
