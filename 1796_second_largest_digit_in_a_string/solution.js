class Solution {
  /**
   * @param {string} s
   * @return {number}
   */
  secondHighest(s) {
    let maxDigit = -1;
    let secondMaxDigit = -1;

    for (let i = 0; i < s.length; i++) {
      const c = s[i];
      if (c >= '0' && c <= '9') {
        const digit = parseInt(c, 10);
        if (digit > maxDigit) {
          secondMaxDigit = maxDigit;
          maxDigit = digit;
        } else if (digit < maxDigit && digit > secondMaxDigit) {
          secondMaxDigit = digit;
        }
      }
    }

    return secondMaxDigit;
  }
}