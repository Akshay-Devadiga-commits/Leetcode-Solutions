class Solution {
    maxProduct(nums) {
        nums.sort((a, b) => a - b);
        const n = nums.length;
        
        const p1 = nums[n - 1] * nums[n - 2] * nums[n - 3];
        const p2 = nums[0] * nums[1] * nums[n - 1];
        
        const maxAbsPair = Math.max(
            Math.abs(nums[0] * nums[1]),
            Math.abs(nums[0] * nums[n - 1]),
            Math.abs(nums[n - 1] * nums[n - 2])
        );
        const p3 = maxAbsPair * 100000;
        
        return Math.max(p1, p2, p3);
    }
}