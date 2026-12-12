package main

import (
	"sort"
)

type Solution struct{}

func (s *Solution) MaxProduct(nums []int) int64 {
	sort.Ints(nums)
	n := len(nums)
	
	p1 := int64(nums[n-1]) * int64(nums[n-2]) * int64(nums[n-3])
	p2 := int64(nums[0]) * int64(nums[1]) * int64(nums[n-1])
	
	abs := func(x int64) int64 {
		if x < 0 {
			return -x
		}
		return x
	}
	
	max := func(a, b int64) int64 {
		if a > b {
			return a
		}
		return b
	}
	
	maxAbsPair := max(
		abs(int64(nums[0])*int64(nums[1])),
		max(
			abs(int64(nums[0])*int64(nums[n-1])),
			abs(int64(nums[n-1])*int64(nums[n-2])),
		),
	)
	p3 := maxAbsPair * 100000
	
	return max(p1, max(p2, p3))
}