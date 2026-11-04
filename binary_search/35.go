package main

import (
	"fmt"
)

func main() {
	fmt.Println(run())
}

func run() int {
	nums := []int{1, 3, 5, 6}
	target := 7
	if len(nums) == 0 {
		return -1
	}
	st, end := 0, len(nums)-1
	for st <= end {
		x := (end + st) / 2
		if nums[x] == target {
			return x
		} else if nums[x] < target {
			st = x + 1
		} else {
			end = x - 1
		}
		if st > end {
			return st
		}
	}
	return -1
}
