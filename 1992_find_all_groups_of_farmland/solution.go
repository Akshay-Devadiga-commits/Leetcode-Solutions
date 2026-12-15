func findFarmland(land [][]int) [][]int {
    m := len(land)
    n := len(land[0])
    var result [][]int

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if land[i][j] == 1 {
                r2 := i
                c2 := j
                for r2+1 < m && land[r2+1][j] == 1 {
                    r2++
                }
                for c2+1 < n && land[i][c2+1] == 1 {
                    c2++
                }
                for r := i; r <= r2; r++ {
                    for c := j; c <= c2; c++ {
                        land[r][c] = 0
                    }
                }
                result = append(result, []int{i, j, r2, c2})
            }
        }
    }

    return result
}