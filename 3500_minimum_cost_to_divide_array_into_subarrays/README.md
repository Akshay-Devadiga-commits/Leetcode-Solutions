# 3500. Minimum Cost to Divide Array Into Subarrays

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=YVnCawEWtG0)

**[Get the complete code and solution notes at the link in the description!](https://www.youtube.com/watch?v=YVnCawEWtG0)**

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

You are given two integer arrays,  nums  and  cost , of the same size, and an integer  k .


You can divide  nums  into  subarrays . The cost of the  i^th  subarray consisting of elements  nums[l..r]  is:




(nums[0] + nums[1] + ... + nums[r] + k * i) * (cost[l] + cost[l + 1] + ... + cost[r]) .




Note  that  i  represents the order of the subarray: 1 for the first subarray, 2 for the second, and so on.


Return the  minimum  total cost possible from any valid division.

## Approach: Array Approach

This solution uses the Array Approach with time complexity O(n^2) and auxiliary space O(n). It achieves optimal performance by taking advantage of Array, Dynamic Programming, Prefix Sum.

## Complexity

- **Time Complexity:** `O(n^2)`
- **Space Complexity:** `O(n)`
