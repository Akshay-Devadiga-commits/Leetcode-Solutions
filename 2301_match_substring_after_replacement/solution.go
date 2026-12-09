func matchReplacement(s string, sub string, mappings [][]string) bool {
    isMapped := make([][]bool, 128)
    for i := range isMapped {
        isMapped[i] = make([]bool, 128)
    }

    for _, m := range mappings {
        oldChar := m[0][0]
        newChar := m[1][0]
        isMapped[oldChar][newChar] = true
    }

    for i := 0; i <= len(s)-len(sub); i++ {
        if canTransform(s, i, sub, isMapped) {
            return true
        }
    }

    return false
}

func canTransform(s string, start int, sub string, isMapped [][]bool) bool {
    for i := 0; i < len(sub); i++ {
        a := sub[i]
        b := s[start+i]
        if a != b && !isMapped[a][b] {
            return false
        }
    }
    return true
}