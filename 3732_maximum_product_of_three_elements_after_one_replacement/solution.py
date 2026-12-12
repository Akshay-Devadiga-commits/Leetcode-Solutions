class Solution:
    def maxProduct(self, nums: List[int]) -> int:
        nums.sort()
        n = len(nums)
        
        p1 = nums[n - 1] * nums[n - 2] * nums[n - 3]
        p2 = nums[0] * nums[1] * nums[n - 1]
        
        max_abs_pair = max(
            abs(nums[0] * nums[1]),
            abs(nums[0] * nums[n - 1]),
            abs(nums[n - 1] * nums[n - 2])
        )
        p3 = max_abs_pair * 100000
        
        return max(p1, p2, p3)