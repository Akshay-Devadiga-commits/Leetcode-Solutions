# 1844. Replace All Digits with Characters

![Difficulty](https://img.shields.io/badge/Difficulty-Easy-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=2m89o-bIrQ8)

**[Master string manipulation algorithms with clean, optimal Python solutions and subscribe for more deep-dive tutorials!](https://www.youtube.com/watch?v=2m89o-bIrQ8)**

**YouTube Playlist:** [Easy LeetCode Problems Playlist](https://www.youtube.com/playlist?list=PLO_wgoXxiqtY)

## Solutions

| Language | Solution File |
|---|---|
| Python 3 | [`solution.py`](solution.py) |
| Java | [`Solution.java`](Solution.java) |
| C++ | [`solution.cpp`](solution.cpp) |
| JavaScript | [`solution.js`](solution.js) |
| Go | [`solution.go`](solution.go) |

## Problem Statement

You are given a  0-indexed  string  s  that has lowercase English letters in its  even  indices and digits in its  odd  indices.


You must perform an operation  shift(c, x) , where  c  is a character and  x  is a digit, that returns the  x^th  character after  c .




For example,  shift('a', 5) = 'f'  and  shift('x', 0) = 'x' .




For every  odd  index  i , you want to replace the digit  s[i]  with the result of the  shift(s[i-1], s[i])  operation.


Return  s   after replacing all digits. It is  guaranteed  that   shift(s[i-1], s[i])   will never exceed   'z' .


Note  that  shift(c, x)  is  not  a preloaded function, but an operation  to be implemented  as part of the solution.

## Approach: String Approach

This solution uses the String Approach with time complexity O(n) and auxiliary space O(n). It achieves optimal performance by taking advantage of String.

## Complexity

- **Time Complexity:** `O(n)`
- **Space Complexity:** `O(n)`
