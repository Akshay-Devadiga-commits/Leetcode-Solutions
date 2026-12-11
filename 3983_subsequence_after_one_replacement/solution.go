package main

type Solution struct{}

func (s *Solution) canMakeSubsequence(strS string, strT string) bool {
    i := 0
    j := 0
    replaced := false

    for i < len(strS) && j < len(strT) {
        if strS[i] == strT[j] {
            i++
            j++
        } else if !replaced {
            replaced = true
            i++
            j++
        } else {
            j++
        }
    }

    return i == len(strS)
}