package main

import (
	"sort"
)

type Solution struct{}

func (s *Solution) minDeletion(str string, k int) int {
	counts := make(map[rune]int)
	for _, ch := range str {
		counts[ch]++
	}

	if len(counts) <= k {
		return 0
	}

	var freqs []int
	for _, freq := range counts {
		freqs = append(freqs, freq)
	}

	sort.Ints(freqs)

	deletions := 0
	toDelete := len(freqs) - k
	for i := 0; i < toDelete; i++ {
		deletions += freqs[i]
	}

	return deletions
}