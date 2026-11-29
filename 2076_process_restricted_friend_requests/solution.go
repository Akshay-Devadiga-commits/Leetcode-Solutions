// Union-find template
type UnionFind struct {
	parent []int
	size   []int
	n      int
	// Current number of connected components
	setCount int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}
	return &UnionFind{
		parent:   parent,
		size:     size,
		n:        n,
		setCount: n,
	}
}

func (uf *UnionFind) Findset(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Findset(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Unite(x, y int) bool {
	x = uf.Findset(x)
	y = uf.Findset(y)
	if x == y {
		return false
	}
	if uf.size[x] < uf.size[y] {
		x, y = y, x
	}
	uf.parent[y] = x
	uf.size[x] += uf.size[y]
	uf.setCount--
	return true
}

func (uf *UnionFind) Connected(x, y int) bool {
	x = uf.Findset(x)
	y = uf.Findset(y)
	return x == y
}

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	uf := NewUnionFind(n)
	ans := make([]bool, 0, len(requests))
	for _, req := range requests {
		x, y := uf.Findset(req[0]), uf.Findset(req[1])
		if x != y {
			check := true
			for _, res := range restrictions {
				u, v := uf.Findset(res[0]), uf.Findset(res[1])
				if (x == u && y == v) || (x == v && y == u) {
					check = false
					break
				}
			}
			if check {
				ans = append(ans, true)
				uf.Unite(x, y)
			} else {
				ans = append(ans, false)
			}
		} else {
			ans = append(ans, true)
		}
	}
	return ans
}