#include <vector>
#include <algorithm>
#include <cmath>

class Solution {
public:
    long long maxProduct(std::vector<int>& nums) {
        std::sort(nums.begin(), nums.end());
        int n = nums.size();
        
        long long p1 = (long long)nums[n - 1] * nums[n - 2] * nums[n - 3];
        long long p2 = (long long)nums[0] * nums[1] * nums[n - 1];
        
        long long maxAbsPair = std::max({
            std::abs((long long)nums[0] * nums[1]),
            std::abs((long long)nums[0] * nums[n - 1]),
            std::abs((long long)nums[n - 1] * nums[n - 2])
        });
        long long p3 = maxAbsPair * 100000LL;
        
        return std::max({p1, p2, p3});
    }
};