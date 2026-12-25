class Solution {
    /**
     * @param {number} n
     * @param {number} presses
     * @return {number}
     */
    flipLights(n, presses) {
        n = Math.min(n, 3);
        
        if (presses === 0) return 1;
        if (presses === 1) return [2, 3, 4][n - 1];
        if (presses === 2) return [2, 4, 7][n - 1];
        
        return [2, 4, 8][n - 1];
    }
}