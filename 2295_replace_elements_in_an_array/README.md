# 2295. Replace Elements in an Array

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=Ig49iEoxHME)

**[All code files and visualizers are available at the link in the description. Happy coding!](https://www.youtube.com/watch?v=Ig49iEoxHME)**

**YouTube Playlist:** [Medium LeetCode Problems Playlist](https://www.youtube.com/playlist?list=PLDwpLRpPSYZI)

## Solutions

| Language | Solution File |
|---|---|
| Python 3 | [`solution.py`](solution.py) |
| Java | [`Solution.java`](Solution.java) |
| C++ | [`solution.cpp`](solution.cpp) |
| JavaScript | [`solution.js`](solution.js) |
| Go | [`solution.go`](solution.go) |

## Problem Statement

You are given a  0-indexed  array  nums  that consists of  n   distinct  positive integers. Apply  m  operations to this array, where in the  i^th  operation you replace the number  operations[i][0]  with  operations[i][1] .


It is guaranteed that in the  i^th  operation:




operations[i][0]   exists  in  nums .


operations[i][1]  does  not  exist in  nums .




Return  the array obtained after applying all the operations .

## Approach: Array Approach

This solution uses the Array Approach with time complexity O(n + m) and auxiliary space O(n). It achieves optimal performance by taking advantage of Array, Hash Table, Simulation.

## Complexity

- **Time Complexity:** `O(n + m)`
- **Space Complexity:** `O(n)`
