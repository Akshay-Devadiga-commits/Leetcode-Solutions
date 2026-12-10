type Solution struct{}

func (s *Solution) arrayChange(nums []int, operations [][]int) []int {
    numToIndex := make(map[int]int, len(nums))
    for i, num := range nums {
        numToIndex[num] = i
    }
    
    for _, op := range operations {
        original := op[0]
        replaced := op[1]
        index := numToIndex[original]
        nums[index] = replaced
        delete(numToIndex, original)
        numToIndex[replaced] = index
    }
    
    return nums
}