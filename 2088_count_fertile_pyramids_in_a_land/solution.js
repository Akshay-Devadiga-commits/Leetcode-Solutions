class Solution {
    countPyramids(grid) {
        const m = grid.length;
        const n = grid[0].length;
        
        const count = (g) => {
            const dp = g.map(row => [...row]);
            let ans = 0;
            for (let i = m - 2; i >= 0; --i) {
                for (let j = 1; j < n - 1; ++j) {
                    if (dp[i][j] === 1) {
                        dp[i][j] = Math.min(dp[i + 1][j - 1], dp[i + 1][j], dp[i + 1][j + 1]) + 1;
                        ans += dp[i][j] - 1;
                    }
                }
            }
            return ans;
        };
        
        let ans = count(grid);
        const reversedGrid = [...grid].reverse().map(row => [...row]);
        ans += count(reversedGrid);
        return ans;
    }
}