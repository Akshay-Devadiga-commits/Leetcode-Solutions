class Solution {
  /**
   * @param {string} s
   * @return {number}
   */
  appealSum(s) {
    const n = s.length;
    let ans = 0;
    const lastSeen = new Map();

    for (let i = 0; i < n; i++) {
      const c = s[i];
      const prevIndex = lastSeen.has(c) ? lastSeen.get(c) : -1;
      ans += (i - prevIndex) * (n - i);
      lastSeen.set(c, i);
    }

    return ans;
  }
}