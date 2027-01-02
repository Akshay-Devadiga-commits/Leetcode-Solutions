package main

import (
	"unicode"
)

type Solution struct{}

func (s *Solution) SecondHighest(str string) int {
	maxDigit := -1
	secondMaxDigit := -1

	for _, c := range str {
		if unicode.IsDigit(c) {
			digit := int(c - '0')
			if digit > maxDigit {
				secondMaxDigit = maxDigit
				maxDigit = digit
			} else if maxDigit > digit && digit > secondMaxDigit {
				secondMaxDigit = digit
			}
		}
	}

	return secondMaxDigit
}