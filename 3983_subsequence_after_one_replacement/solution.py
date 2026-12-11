class Solution:
    def canMakeSubsequence(self, s: str, t: str) -> bool:
        i, j = 0, 0
        n, m = len(s), len(t)
        replaced = False
        
        while i < n and j < m:
            # Check if s[i] matches t[j] directly or via cyclic shift
            s_char = s[i]
            t_char = t[j]
            
            # Next character in alphabet with wrap around
            next_char = chr(ord('a') + (ord(s_char) - ord('a') + 1) % 26)
            
            if s_char == t_char:
                i += 1
                j += 1
            elif not replaced and (next_char == t_char):
                replaced = True
                i += 1
                j += 1
            else:
                j += 1
                
        return i == n