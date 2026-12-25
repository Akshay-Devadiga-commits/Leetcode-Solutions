# 672. Bulb Switcher II

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=k_Tj3yl7rdE)

**[All code files and visualizer notes are available at the link in the description. Happy coding!](https://www.youtube.com/watch?v=k_Tj3yl7rdE)**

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

There is a room with  n  bulbs labeled from  1  to  n  that all are turned on initially, and  four buttons  on the wall. Each of the four buttons has a different functionality where:




Button 1:  Flips the status of all the bulbs.


Button 2:  Flips the status of all the bulbs with even labels (i.e.,  2, 4, ... ).


Button 3:  Flips the status of all the bulbs with odd labels (i.e.,  1, 3, ... ).


Button 4:  Flips the status of all the bulbs with a label  j = 3k + 1  where  k = 0, 1, 2, ...  (i.e.,  1, 4, 7, 10, ... ).




You must make  exactly   presses  button presses in total. For each press, you may pick  any  of the four buttons to press.


Given the two integers  n  and  presses , return  the number of  different possible statuses  after performing all  presses  button presses .

## Approach: Bit Manipulation Approach

This solution uses the Bit Manipulation Approach with time complexity O(1) and auxiliary space O(1). It achieves optimal performance by taking advantage of Bit Manipulation, Breadth-First Search, Depth-First Search, Math.

## Complexity

- **Time Complexity:** `O(1)`
- **Space Complexity:** `O(1)`
