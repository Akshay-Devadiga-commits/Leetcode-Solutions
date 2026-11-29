# 2076. Process Restricted Friend Requests

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-blue?style=flat-square)

### Video Walkthrough & Visual Execution

[![Video Walkthrough & Visual Execution](thumbnail.png)](https://www.youtube.com/watch?v=KGg2bGNSwo0)

**[Subscribe for clear, visual Data Structures & Algorithms breakdowns!](https://www.youtube.com/watch?v=KGg2bGNSwo0)**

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

You are given an integer  n  indicating the number of people in a network. Each person is labeled from  0  to  n - 1 .


You are also given a  0-indexed  2D integer array  restrictions , where  restrictions[i] = [x_i, y_i]  means that person  x_i  and person  y_i   cannot  become  friends ,   either  directly  or  indirectly  through other people.


Initially, no one is friends with each other. You are given a list of friend requests as a  0-indexed  2D integer array  requests , where  requests[j] = [u_j, v_j]  is a friend request between person  u_j  and person  v_j .


A friend request is  successful  if  u_j  and  v_j  can be  friends . Each friend request is processed in the given order (i.e.,  requests[j]  occurs before  requests[j + 1] ), and upon a successful request,  u_j  and  v_j   become direct friends  for all future friend requests.


Return  a  boolean array   result ,  where each  result[j]  is  true  if the  j^th  friend request is  successful  or  false  if it is not .


Note:  If  u_j  and  v_j  are already direct friends, the request is still  successful .

## Approach: Official Approach 1

Official LeetCode solution.

## Complexity

- **Time Complexity:** `O(n)`
- **Space Complexity:** `O(1)`
