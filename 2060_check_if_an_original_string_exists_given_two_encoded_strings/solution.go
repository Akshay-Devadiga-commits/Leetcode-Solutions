package main

import (
	"strconv"
)

type Solution struct{}

func (s *Solution) PossiblyEquals(s1 string, s2 string) bool {
	n1, n2 := len(s1), len(s2)
	memo := make([][]map[int]bool, n1+1)
	for i := range memo {
		memo[i] = make([]map[int]bool, n2+1)
		for j := range memo[i] {
			memo[i][j] = make(map[int]bool)
		}
	}

	var getNextLetterIndex func(s string, i int) int
	getNextLetterIndex = func(s string, i int) int {
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		return j
	}

	var getNums func(s string) []int
	getNums = func(s string) []int {
		val, _ := strconv.Atoi(s)
		nums := []int{val}
		if len(s) == 2 {
			d0, _ := strconv.Atoi(s[0:1])
			d1, _ := strconv.Atoi(s[1:2])
			nums = append(nums, d0+d1)
		} else if len(s) == 3 {
			d0, _ := strconv.Atoi(s[0:1])
			d1, _ := strconv.Atoi(s[1:2])
			d2, _ := strconv.Atoi(s[2:3])
			d12, _ := strconv.Atoi(s[1:3])
			d01, _ := strconv.Atoi(s[0:2])
			nums = append(nums, d0+d12)
			nums = append(nums, d01+d2)
			nums = append(nums, d0+d1+d2)
		}
		return nums
	}

	var dp func(i, j, paddingDiff int) bool
	dp = func(i, j, paddingDiff int) bool {
		if val, ok := memo[i][j][paddingDiff]; ok {
			return val
		}
		if i == n1 && j == n2 {
			return paddingDiff == 0
		}

		if i < n1 && s1[i] >= '0' && s1[i] <= '9' {
			nextIdx := getNextLetterIndex(s1, i)
			for _, num := range getNums(s1[i:nextIdx]) {
				if dp(nextIdx, j, paddingDiff+num) {
					memo[i][j][paddingDiff] = true
					return true
				}
			}
		} else if j < n2 && s2[j] >= '0' && s2[j] <= '9' {
			nextIdx := getNextLetterIndex(s2, j)
			for _, num := range getNums(s2[j:nextIdx]) {
				if dp(i, nextIdx, paddingDiff-num) {
					memo[i][j][paddingDiff] = true
					return true
				}
			}
		} else if paddingDiff > 0 {
			if j < n2 {
				res := dp(i, j+1, paddingDiff-1)
				memo[i][j][paddingDiff] = res
				return res
			}
		} else if paddingDiff < 0 {
			if i < n1 {
				res := dp(i+1, j, paddingDiff+1)
				memo[i][j][paddingDiff] = res
				return res
			}
		} else {
			if i < n1 && j < n2 && s1[i] == s2[j] {
				res := dp(i+1, j+1, 0)
				memo[i][j][paddingDiff] = res
				return res
			}
		}

		memo[i][j][paddingDiff] = false
		return false
	}

	return dp(0, 0, 0)
}