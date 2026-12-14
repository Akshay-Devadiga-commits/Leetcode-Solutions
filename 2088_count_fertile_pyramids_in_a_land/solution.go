package main

type Solution struct{}

func (s *Solution) countPyramids(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])
    
    count := func(g [][]int) int {
        dp := make([][]int, m)
        for i := 0; i < m; i++ {
            dp[i] = make([]int, n)
            copy(dp[i], g[i])
        }
        ans := 0
        for i := m - 2; i >= 0; i-- {
            for j := 1; j < n - 1; j++ {
                if dp[i][j] > 0 {
                    minVal := dp[i+1][j-1]
                    if dp[i+1][j] < minVal {
                        minVal = dp[i+1][j]
                    }
                    if dp[i+1][j+1] < minVal {
                        minVal = dp[i+1][j+1]
                    }
                    dp[i][j] = minVal + 1
                    ans += dp[i][j] - 1
                }
            }
        }
        return ans
    }
    
    ans := count(grid)
    reversedGrid := make([][]int, m)
    for i := 0; i < m; i++ {
        reversedGrid[i] = make([]int, n)
        copy(reversedGrid[i], grid[m-1-i])
    }
    ans += count(reversedGrid)
    return ans
}