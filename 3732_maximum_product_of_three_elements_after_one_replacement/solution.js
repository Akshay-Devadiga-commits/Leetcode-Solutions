class Solution {
    maxProduct(nums) {
        nums.sort((a, b) => a - b);
        const n = nums.length;
        let maxProd = -Infinity;
        
        // Option 1: Keep three original elements, consider standard max product of 3 elements
        // Without replacement, max product of 3 from sorted array:
        // nums[n-1] * nums[n-2] * nums[n-3], or nums[0] * nums[1] * nums[n-1]
        
        // But we can replace ONE element. We can replace an element to maximize the product.
        // If we pick two elements from the array, say x and y, we can multiply them by 10^5 or -10^5.
        // Let's test combinations using the smallest two and largest two elements.
        
        const min1 = nums[0];
        const min2 = nums[1];
        const max1 = nums[n - 1];
        const max2 = nums[n - 2];
        const max3 = nums[n - 3];
        
        // Try replacing one element to form products
        // We can use 10^5 or -10^5 as the replacement value 'R'
        const R_pos = 100000;
        const R_neg = -100000;
        
        // Case A: Product of three original elements
        maxProd = Math.max(maxProd, max1 * max2 * max3);
        maxProd = Math.max(maxProd, min1 * min2 * max1);
        
        // Case B: Replace one element. We select two elements from nums and multiply by R_pos or R_neg.
        // Possible pairs from extremes:
        const extremes = [min1, min2, max2, max1];
        for (let i = 0; i < extremes.length; i++) {
            for (let j = i + 1; j < extremes.length; j++) {
                maxProd = Math.max(maxProd, extremes[i] * extremes[j] * R_pos);
                maxProd = Math.max(maxProd, extremes[i] * extremes[j] * R_neg);
            }
        }
        
        // Also test taking one extreme element and multiplying by R_pos^2? No, we need 3 elements at distinct indices.
        // What if we replace an element to make a product with just 1 existing element and 2 replacements? Problem says 'replace exactly one element', so we have N-1 original elements left.
        // Thus a triplet consists of either:
        // - 3 original elements
        // - 2 original elements and 1 replacement
        // - 1 original element and 2 replacements (wait, we can only replace ONE element total in the array! So we can have at most 1 replacement in our triplet).
        // Ah, 'replace exactly one element in the array'. This means the array has one modified element. Any triplet can contain at most ONE replaced element.
        
        // Let's re-evaluate: Triplet has 3 elements from the modified array.
        // 1. All 3 are original elements (replacement not used in the triplet).
        // 2. 2 are original elements, 1 is the replaced element.
        
        // For 2 original + 1 replacement:
        // We can pick any two elements from nums, say nums[i] and nums[j], and multiply by R (either 10^5 or -10^5).
        for (let i = 0; i < n; i++) {
            for (let j = i + 1; j < n; j++) {
                // To optimize, we only need to check pairs from the extremes (min1, min2, max1, max2, max3)
            }
        }
        
        // Let's check all pairs among min1, min2, max1, max2 with R_pos and R_neg
        const pool = [min1, min2, max1, max2];
        for (let i = 0; i < pool.length; i++) {
            for (let j = i + 1; j < pool.length; j++) {
                maxProd = Math.max(maxProd, pool[i] * pool[j] * R_pos);
                maxProd = Math.max(maxProd, pool[i] * pool[j] * R_neg);
            }
        }
        
        // What if we replace an element that is NOT part of the triplet? Then the triplet is just 3 original elements.
        maxProd = Math.max(maxProd, max1 * max2 * max3);
        maxProd = Math.max(maxProd, min1 * min2 * max1);
        
        return maxProd;
    }
}