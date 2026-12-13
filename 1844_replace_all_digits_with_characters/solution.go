package main

import (
	"fmt"
)

type Solution struct{}

func (s *Solution) replaceDigits(str string) string {
	bytes := []byte(str)
	for i := 1; i < len(bytes); i += 2 {
		bytes[i] = bytes[i-1] + (bytes[i] - '0')
	}
	return string(bytes)
}