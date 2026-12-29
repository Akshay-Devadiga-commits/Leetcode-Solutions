func maxProfit(n int, edges [][]int, score []int) int {
	maxMask := 1 << n
	need := make([]int, n)
	dp := make([]int, maxMask)
	for i := range dp {
		dp[i] = -1
	}
	dp[0] = 0
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		need[v] |= 1 << u
	}
	for mask := 0; mask < maxMask; mask++ {
		if dp[mask] == -1 {
			continue
		}
		pos := 0
		temp := mask
		for temp > 0 {
			pos += temp & 1
			temp >>= 1
		}
		pos += 1
		for i := 0; i < n; i++ {
			if (mask>>i)&1 == 1 {
				continue
			}
			if (mask & need[i]) == need[i] {
				newMask := mask | (1 << i)
				currentProfit := dp[mask] + score[i]*pos
				if currentProfit > dp[newMask] {
					dp[newMask] = currentProfit
				}
			}
		}
	}
	return dp[maxMask - 1]
}