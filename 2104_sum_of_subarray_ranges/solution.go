func subArrayRanges(nums []int) int64 {
    n := len(nums)
    getPrevNext := func(isGreater bool) ([]int, []int) {
        prev := make([]int, n)
        next := make([]int, n)
        for i := 0; i < n; i++ {
            prev[i] = -1
            next[i] = n
        }
        stack := []int{}
        for i := 0; i < n; i++ {
            for len(stack) > 0 {
                top := stack[len(stack)-1]
                cond := false
                if isGreater {
                    cond = nums[top] > nums[i]
                } else {
                    cond = nums[top] < nums[i]
                }
                if cond {
                    stack = stack[:len(stack)-1]
                    next[top] = i
                } else {
                    break
                }
            }
            if len(stack) > 0 {
                prev[i] = stack[len(stack)-1]
            }
            stack = append(stack, i)
        }
        return prev, next
    }

    prevGt, nextGt := getPrevNext(false)
    prevLt, nextLt := getPrevNext(true)

    var ans int64 = 0
    for i, num := range nums {
        leftGt := int64(i - prevGt[i])
        rightGt := int64(nextGt[i] - i)
        leftLt := int64(i - prevLt[i])
        rightLt := int64(nextLt[i] - i)
        val := int64(num)
        ans += val * leftGt * rightGt - val * leftLt * rightLt
    }
    return ans
}