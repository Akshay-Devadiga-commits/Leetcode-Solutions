# 278. First Bad Version

![Difficulty](https://img.shields.io/badge/Difficulty-Easy-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=VZnYlZ53dEg)

**[All code files and visualizer code are available at the link in the description. Happy coding!](https://www.youtube.com/watch?v=VZnYlZ53dEg)**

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

You are a product manager and currently leading a team to develop a new product. Unfortunately, the latest version of your product fails the quality check. Since each version is developed based on the previous version, all the versions after a bad version are also bad.


Suppose you have  n  versions  [1, 2, ..., n]  and you want to find out the first bad one, which causes all the following ones to be bad.


You are given an API  bool isBadVersion(version)  which returns whether  version  is bad. Implement a function to find the first bad version. You should minimize the number of calls to the API.

## Approach: Binary Search Approach

This solution uses the Binary Search Approach with time complexity O(log n) and auxiliary space O(1). It achieves optimal performance by taking advantage of Binary Search, Interactive.

## Complexity

- **Time Complexity:** `O(log n)`
- **Space Complexity:** `O(1)`
