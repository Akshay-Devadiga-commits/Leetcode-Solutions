class Solution {
  possiblyEquals(s1, s2) {
    const memo = Array.from({ length: s1.length + 1 }, () =>
      Array.from({ length: s2.length + 1 }, () => new Map())
    );

    const getNextLetterIndex = (s, i) => {
      let j = i;
      while (j < s.length && s[j] >= '0' && s[j] <= '9') {
        j++;
      }
      return j;
    };

    const getNums = (s) => {
      const nums = new Set([parseInt(s, 10)]);
      if (s.length === 2) {
        nums.add(parseInt(s[0], 10) + parseInt(s[1], 10));
      } else if (s.length === 3) {
        nums.add(parseInt(s[0], 10) + parseInt(s.substring(1, 3), 10));
        nums.add(parseInt(s.substring(0, 2), 10) + parseInt(s[2], 10));
        nums.add(parseInt(s[0], 10) + parseInt(s[1], 10) + parseInt(s[2], 10));
      }
      return nums;
    };

    const dp = (i, j, paddingDiff) => {
      if (memo[i][j].has(paddingDiff)) {
        return memo[i][j].get(paddingDiff);
      }
      if (i === s1.length && j === s2.length) {
        return paddingDiff === 0;
      }

      if (i < s1.length && s1[i] >= '0' && s1[i] <= '9') {
        const nextIdx = getNextLetterIndex(s1, i);
        const nums = getNums(s1.substring(i, nextIdx));
        for (const num of nums) {
          if (dp(nextIdx, j, paddingDiff + num)) {
            memo[i][j].set(paddingDiff, true);
            return true;
          }
        }
      } else if (j < s2.length && s2[j] >= '0' && s2[j] <= '9') {
        const nextIdx = getNextLetterIndex(s2, j);
        const nums = getNums(s2.substring(j, nextIdx));
        for (const num of nums) {
          if (dp(i, nextIdx, paddingDiff - num)) {
            memo[i][j].set(paddingDiff, true);
            return true;
          }
        }
      } else if (paddingDiff > 0) {
        if (j < s2.length) {
          const res = dp(i, j + 1, paddingDiff - 1);
          memo[i][j].set(paddingDiff, res);
          return res;
        }
      } else if (paddingDiff < 0) {
        if (i < s1.length) {
          const res = dp(i + 1, j, paddingDiff + 1);
          memo[i][j].set(paddingDiff, res);
          return res;
        }
      } else {
        if (i < s1.length && j < s2.length && s1[i] === s2[j]) {
          const res = dp(i + 1, j + 1, 0);
          memo[i][j].set(paddingDiff, res);
          return res;
        }
      }

      memo[i][j].set(paddingDiff, false);
      return false;
    };

    return dp(0, 0, 0);
  }
}