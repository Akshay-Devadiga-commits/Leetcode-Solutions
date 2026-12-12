import java.util.Arrays;

class Solution {
    public long maxProduct(int[] nums) {
        Arrays.sort(nums);
        int n = nums.length;
        
        long p1 = (long) nums[n - 1] * nums[n - 2] * nums[n - 3];
        long p2 = (long) nums[0] * nums[1] * nums[n - 1];
        
        long maxAbsPair = Math.max(
            Math.abs((long) nums[0] * nums[1]),
            Math.max(
                Math.abs((long) nums[0] * nums[n - 1]),
                Math.abs((long) nums[n - 1] * nums[n - 2])
            )
        );
        long p3 = maxAbsPair * 100000L;
        
        return Math.max(Math.max(p1, p2), p3);
    }
}