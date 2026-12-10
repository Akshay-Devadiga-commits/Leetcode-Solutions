class Solution {
    arrayChange(nums, operations) {
        const numToIndex = new Map();
        for (let i = 0; i < nums.length; i++) {
            numToIndex.set(nums[i], i);
        }
        for (const [original, replaced] of operations) {
            const index = numToIndex.get(original);
            nums[index] = replaced;
            numToIndex.delete(original);
            numToIndex.set(replaced, index);
        }
        return nums;
    }
}