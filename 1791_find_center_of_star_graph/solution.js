class Solution {
    /**
     * @param {number[][]} edges
     * @return {number}
     */
    findCenter(edges) {
        const [u, v] = edges[0];
        const [x, y] = edges[1];
        if (u === x || u === y) {
            return u;
        }
        return v;
    }
}