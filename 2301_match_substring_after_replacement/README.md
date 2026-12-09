# 2301. Match Substring After Replacement

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=TTE5fVqz9G8)

**[All code files and visualizers are available at the link in the description. Happy coding!](https://www.youtube.com/watch?v=TTE5fVqz9G8)**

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

You are given two strings  s  and  sub . You are also given a 2D character array  mappings  where  mappings[i] = [old_i, new_i]  indicates that you may perform the following operation  any  number of times:




Replace  a character  old_i  of  sub  with  new_i .




Each character in  sub   cannot  be replaced more than once.


Return  true  if it is possible to make  sub  a substring of  s  by replacing zero or more characters according to  mappings . Otherwise, return  false .


A  substring  is a contiguous non-empty sequence of characters within a string.

## Approach: Array Approach

This solution uses the Array Approach with time complexity O(|texttts||textttsub|) and auxiliary space O(128)^2 = O(1). It achieves optimal performance by taking advantage of Array, Hash Table, String, String Matching.

## Complexity

- **Time Complexity:** `O(|texttts||textttsub|)`
- **Space Complexity:** `O(128)^2 = O(1)`
