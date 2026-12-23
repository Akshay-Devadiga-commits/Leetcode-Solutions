package main

import (
	"fmt"
)

type Solution struct{}

func (this *Solution) appealSum(s string) int64 {
	n := len(s)
	var ans int64 = 0
	lastSeen := make(map[byte]int)
	
	for i := 0; i < 26; i++ {
		lastSeen[byte('a'+i)] = -1
	}

	for i := 0; i < n; i++ {
		c := s[i]
		prevIndex := lastSeen[c]
		ans += int64(i-prevIndex) * int64(n-i)
		lastSeen[c] = i
	}

	return ans
}