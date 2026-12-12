class Solution:
    def maxProduct(self, nums: List[int]) -> int:
        nums.sort()
        n = len(nums)
        
        min1 = nums[0]
        min2 = nums[1]
        max1 = nums[n - 1]
        max2 = nums[n - 2]
        max3 = nums[n - 3]
        
        # Case 1: Three original elements
        max_prod = max(max1 * max2 * max3, min1 * min2 * max1)
        
        # Case 2: Two original elements and one replacement (10^5 or -10^5)
        pool = [min1, min2, max1, max2]
        replacements = [100000, -100000]
        
        for i in range(len(pool)):
            for j in range(i + 1, len(pool)):
                for r in replacements:
                    max_prod = max(max_prod, pool[i] * pool[j] * r)
                    
        return max_prod