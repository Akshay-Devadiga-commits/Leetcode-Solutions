# 2060. Check if an Original String Exists Given Two Encoded Strings

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=tSSIdsig278)

**[Check out the complete code and multi-language solutions on GitHub at the link in the description!](https://www.youtube.com/watch?v=tSSIdsig278)**

**YouTube Playlist:** [Hard LeetCode Problems Playlist](https://www.youtube.com/playlist?list=PLWnvKaA3LMvs)

## Solutions

| Language | Solution File |
|---|---|
| Python 3 | [`solution.py`](solution.py) |
| Java | [`Solution.java`](Solution.java) |
| C++ | [`solution.cpp`](solution.cpp) |
| JavaScript | [`solution.js`](solution.js) |
| Go | [`solution.go`](solution.go) |

## Problem Statement

An original string, consisting of lowercase English letters, can be encoded by the following steps:




Arbitrarily  split  it into a  sequence  of some number of  non-empty  substrings.


Arbitrarily choose some elements (possibly none) of the sequence, and  replace  each with  its length  (as a numeric string).


Concatenate  the sequence as the encoded string.




For example,  one way  to encode an original string  "abcdefghijklmnop"  might be:




Split it as a sequence:  ["ab", "cdefghijklmn", "o", "p"] .


Choose the second and third elements to be replaced by their lengths, respectively. The sequence becomes  ["ab", "12", "1", "p"] .


Concatenate the elements of the sequence to get the encoded string:  "ab121p" .




Given two encoded strings  s1  and  s2 , consisting of lowercase English letters and digits  1-9  (inclusive), return  true  if there exists an original string that could be encoded as  both   s1  and  s2 . Otherwise, return  false .


Note : The test cases are generated such that the number of consecutive digits in  s1  and  s2  does not exceed  3 .

## Approach: Dynamic Programming Approach

This solution uses the Dynamic Programming Approach with time complexity O(|texttts1||texttts1|  2000) and auxiliary space O(|texttts1||texttts1|  2000). It achieves optimal performance by taking advantage of Dynamic Programming, String.

## Complexity

- **Time Complexity:** `O(|texttts1||texttts1|  2000)`
- **Space Complexity:** `O(|texttts1||texttts1|  2000)`
