#include <vector>
#include <algorithm>
#include <climits>

class Solution {
public:
    long long maxProduct(std::vector<int>& nums) {
        std::sort(nums.begin(), nums.end());
        int n = nums.size();
        long long maxProd = LLONG_MIN;
        
        long long min1 = nums[0];
        long long min2 = nums[1];
        long long max1 = nums[n - 1];
        long long max2 = nums[n - 2];
        long long max3 = nums[n - 3];
        
        maxProd = std::max(maxProd, max1 * max2 * max3);
        maxProd = std::max(maxProd, min1 * min2 * max1);
        
        long long pool[] = {min1, min2, max1, max2};
        long long replacements[] = {100000LL, -100000LL};
        
        for (int i = 0; i < 4; i++) {
            for (int j = i + 1; j < 4; j++) {
                for (long long r : replacements) {
                    maxProd = std::max(maxProd, pool[i] * pool[j] * r);
                }
            }
        }
        
        return maxProd;
    }
};