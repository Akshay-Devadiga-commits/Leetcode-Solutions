class Solution {
    canMakeSubsequence(s, t) {
        let i = 0;
        let j = 0;
        let replaced = false;
        
        while (i < s.length && j < t.length) {
            if (s[i] === t[j]) {
                i++;
                j++;
            } else if (!replaced) {
                replaced = true;
                i++;
                j++;
            } else {
                j++;
            }
        }
        
        return i === s.length;
    }
}