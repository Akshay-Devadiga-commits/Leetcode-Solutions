class Solution {
  /**
   * @param {string[]} arr
   * @param {number} k
   * @return {string}
   */
  kthDistinct(arr, k) {
    const count = new Map();
    for (const a of arr) {
      count.set(a, (count.get(a) || 0) + 1);
    }
    for (const a of arr) {
      if (count.get(a) === 1) {
        k--;
        if (k === 0) {
          return a;
        }
      }
    }
    return "";
  }
}