package main

type Solution struct{}

func (s *Solution) KthDistinct(arr []string, k int) string {
    count := make(map[string]int)
    for _, a := range arr {
        count[a]++
    }
    
    for _, a := range arr {
        if count[a] == 1 {
            k--
            if k == 0 {
                return a
            }
        }
    }
    
    return ""
}