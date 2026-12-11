class Solution {
public:
    bool canMakeSubsequence(std::string s, std::string t) {
        int i = 0, j = 0;
        bool replaced = false;
        while (i < s.length() && j < t.length()) {
            if (s[i] == t[j]) {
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
        return i == s.length();
    }
};