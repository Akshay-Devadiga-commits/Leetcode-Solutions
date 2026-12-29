# 3530. Maximum Profit from Valid Topological Order in DAG

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=lDlSrgJ1RZA)

**[Check out the full repository linked in the description for multi-language solutions and keep leveling up your coding skills!](https://www.youtube.com/watch?v=lDlSrgJ1RZA)**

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

You are given a  Directed Acyclic Graph (DAG)  with  n  nodes labeled from  0  to  n - 1 , represented by a 2D array  edges , where  edges[i] = [u_i, v_i]  indicates a directed edge from node  u_i  to  v_i . Each node has an associated  score  given in an array  score , where  score[i]  represents the score of node  i .


You must process the nodes in a  valid topological order . Each node is assigned a  1-based position  in the processing order.


The  profit  is calculated by summing up the product of each node's score and its position in the ordering.


Return the  maximum  possible profit achievable with an optimal topological order.


A  topological order  of a DAG is a linear ordering of its nodes such that for every directed edge  u → v , node  u  comes before  v  in the ordering.

## Approach: Array Approach

This solution uses the Array Approach with time complexity O(n  2^n) and auxiliary space O(2^n). It achieves optimal performance by taking advantage of Array, Bit Manipulation, Bitmask, Dynamic Programming, Topological Sort.

## Complexity

- **Time Complexity:** `O(n  2^n)`
- **Space Complexity:** `O(2^n)`
