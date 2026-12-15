# 1992. Find All Groups of Farmland

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=8Hzsqwxj99g)

**[Check out the code link in the description for multi-language implementations in Python, Java, C++, JS, and Go!](https://www.youtube.com/watch?v=8Hzsqwxj99g)**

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

You are given a  0-indexed   m x n  binary matrix  land  where a  0  represents a hectare of forested land and a  1  represents a hectare of farmland.


To keep the land organized, there are designated rectangular areas of hectares that consist  entirely  of farmland. These rectangular areas are called  groups . No two groups are adjacent, meaning farmland in one group is  not  four-directionally adjacent to another farmland in a different group.


land  can be represented by a coordinate system where the top left corner of  land  is  (0, 0)  and the bottom right corner of  land  is  (m-1, n-1) . Find the coordinates of the top left and bottom right corner of each  group  of farmland. A  group  of farmland with a top left corner at  (r_1, c_1)  and a bottom right corner at  (r_2, c_2)  is represented by the 4-length array  [r_1, c_1, r_2, c_2].


Return  a 2D array containing the 4-length arrays described above for each  group  of farmland in  land . If there are no groups of farmland, return an empty array. You may return the answer in  any order .

## Approach: Array Approach

This solution uses the Array Approach with time complexity O(mn) and auxiliary space O(mn). It achieves optimal performance by taking advantage of Array, Breadth-First Search, Depth-First Search, Matrix.

## Complexity

- **Time Complexity:** `O(mn)`
- **Space Complexity:** `O(mn)`
