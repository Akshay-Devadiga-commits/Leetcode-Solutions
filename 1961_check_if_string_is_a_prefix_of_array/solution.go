type Solution struct{}

func (s *Solution) IsPrefixString(str string, words []string) bool {
    var currentPrefix string
    for _, word := range words {
        currentPrefix += word
        if currentPrefix == str {
            return true
        }
        if len(currentPrefix) > len(str) {
            return false
        }
    }
    return false
}