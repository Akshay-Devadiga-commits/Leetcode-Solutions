# 3545. Minimum Deletions for At Most K Distinct Characters

![Difficulty](https://img.shields.io/badge/Difficulty-Easy-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=SM1lMeOnejQ)

**[All code files and visualizer notes are available at the link in the description. Happy coding!](https://www.youtube.com/watch?v=SM1lMeOnejQ)**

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

You are given a string  s  consisting of lowercase English letters, and an integer  k .


Your task is to delete some (possibly none) of the characters in the string so that the number of  distinct  characters in the resulting string is  at most   k .


Return the  minimum  number of deletions required to achieve this.

## Approach: Counting Approach

This solution uses the Counting Approach with time complexity O(n) and auxiliary space O(26) = O(1). It achieves optimal performance by taking advantage of Counting, Greedy, Hash Table, Sorting, String.

## Complexity

- **Time Complexity:** `O(n)`
- **Space Complexity:** `O(26) = O(1)`
