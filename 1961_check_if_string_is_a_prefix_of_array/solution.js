class Solution {
    /**
     * @param {string} s
     * @param {string[]} words
     * @return {boolean}
     */
    isPrefixString(s, words) {
        let currentPrefix = "";
        for (const word of words) {
            currentPrefix += word;
            if (currentPrefix === s) {
                return true;
            }
            if (currentPrefix.length > s.length) {
                return false;
            }
        }
        return false;
    }
}