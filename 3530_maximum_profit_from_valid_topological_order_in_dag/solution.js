class Solution {
    maxProfit(n, edges, score) {
        const maxMask = 1 << n;
        const need = new Array(n).fill(0);
        const dp = new Array(maxMask).fill(-1);
        dp[0] = 0;

        for (const [u, v] of edges) {
            need[v] |= (1 << u);
        }

        for (let mask = 0; mask < maxMask; mask++) {
            if (dp[mask] === -1) continue;

            let pos = 0;
            let temp = mask;
            while (temp > 0) {
                pos += temp & 1;
                temp >>= 1;
            }
            pos += 1;

            for (let i = 0; i < n; i++) {
                if ((mask & (1 << i)) !== 0) continue;
                if ((mask & need[i]) === need[i]) {
                    const newMask = mask | (1 << i);
                    const currentProfit = dp[mask] + score[i] * pos;
                    if (currentProfit > dp[newMask]) {
                        dp[newMask] = currentProfit;
                    }
                }
            }
        }

        return dp[maxMask - 1];
    }
}