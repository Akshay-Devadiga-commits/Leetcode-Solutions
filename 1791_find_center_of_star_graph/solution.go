package main

type Solution struct {}

func (s *Solution) findCenter(edges [][]int) int {
    u, v := edges[0][0], edges[0][1]
    x, y := edges[1][0], edges[1][1]
    if u == x || u == y {
        return u
    }
    return v
}