import (
	"sort"
)

func maxProduct(nums []int) int64 {
	sort.Ints(nums)
	n := len(nums)
	
	var maxProd int64 = -1 << 63
	
	min1 := int64(nums[0])
	min2 := int64(nums[1])
	max1 := int64(nums[n-1])
	max2 := int64(nums[n-2])
	max3 := int64(nums[n-3])
	
	p1 := max1 * max2 * max3
	p2 := min1 * min2 * max1
	if p1 > maxProd {
		maxProd = p1
	}
	if p2 > maxProd {
		maxProd = p2
	}
	
	pool := []int64{min1, min2, max1, max2}
	replacements := []int64{100000, -100000}
	
	for i := 0; i < len(pool); i++ {
		for j := i + 1; j < len(pool); j++ {
			for _, r := range replacements {
				p := pool[i] * pool[j] * r
				if p > maxProd {
					maxProd = p
				}
			}
		}
	}
	
	return maxProd
}