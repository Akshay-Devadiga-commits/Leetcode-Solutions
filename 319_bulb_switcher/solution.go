package main

import (
	"math"
)

type Solution struct{}

func (s *Solution) bulbSwitch(n int) int {
	return int(math.Sqrt(float64(n)))
}