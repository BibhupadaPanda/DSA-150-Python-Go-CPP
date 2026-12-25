# Maximum Subarray

## Problem Statement

Given an integer array `nums`, find the subarray with the largest sum, and return its sum.

A **subarray** is a contiguous, non-empty sequence of elements within an array.

### Example 1

**Input:**
```text
nums = [-2, 1, -3, 4, -1, 2, 1, -5, 4]
```

**Output:**
```text
6
```

**Explanation:**

The subarray `[4, -1, 2, 1]` has the largest sum.

Sum = `4 + (-1) + 2 + 1 = 6`.

### Example 2

**Input:**
```text
nums = [1]
```

**Output:**
```text
1
```

**Explanation:**

The only possible subarray is `[1]`.

### Example 3

**Input:**
```text
nums = [5, 4, -1, 7, 8]
```

**Output:**
```text
23
```

**Explanation:**

The entire array has the largest sum.

Sum = `5 + 4 + (-1) + 7 + 8 = 23`.

---

## Approach 1: Brute Force

### Intuition

Generate every possible contiguous subarray and calculate its sum.

Keep track of the maximum sum encountered.

### Algorithm

1. Initialize `maxSum` with negative infinity.
2. Use an outer loop to select the starting index.
3. Use an inner loop to select the ending index.
4. Calculate the sum of every possible subarray.
5. Update `maxSum` whenever a larger sum is found.
6. Return `maxSum`.

### Code Logic (Basic Brute Force)

```text
maxSum = -infinity

for i = 0 to n-1:
    for j = i to n-1:

        currentSum = 0

        for k = i to j:
            currentSum += nums[k]

        maxSum = max(maxSum, currentSum)

return maxSum
```

### Dry Run

Input:
```text
nums = [1, -2, 3]
```

All possible subarrays:

| Subarray | Sum |
|---|---:|
| [1] | 1 |
| [1, -2] | -1 |
| [1, -2, 3] | 2 |
| [-2] | -2 |
| [-2, 3] | 1 |
| [3] | **3** |

Maximum subarray sum = `3`.

### Complexity Analysis

- **Time Complexity:** O(n³) – Three nested loops are used to generate and calculate subarray sums.
- **Space Complexity:** O(1) – Only a few variables are used.

### Improved Brute Force (Running Sum)

We can eliminate the third loop by maintaining a running sum.

```text
maxSum = -infinity

for i = 0 to n-1:
    currentSum = 0

    for j = i to n-1:
        currentSum += nums[j]
        maxSum = max(maxSum, currentSum)

return maxSum
```

**Complexity:**
- Time: O(n²)
- Space: O(1)

---

## Approach 2: Optimized Approach (Kadane's Algorithm)

### Intuition

Kadane's Algorithm solves this problem in a single traversal.

The key observation is:

**If the sum of the previous subarray is negative, it is better to start a new subarray from the current element.**

At every index, we have two choices:

1. Extend the previous subarray by adding the current element.
2. Start a new subarray from the current element.

We choose whichever gives the larger sum.

### Formula

\[
currentSum = \max(nums[i], currentSum + nums[i])
\]

\[
maxSum = \max(maxSum, currentSum)
\]

### Algorithm

1. Initialize `currentSum = nums[0]`.
2. Initialize `maxSum = nums[0]`.
3. Traverse the array starting from index 1.
4. At every index:
   - Decide whether to extend the previous subarray or start a new one.
   - Update `currentSum`.
   - Update `maxSum` if the current sum is greater.
5. Return `maxSum`.

### Dry Run

Input:
```text
nums = [-2, 1, -3, 4, -1, 2, 1, -5, 4]
```

Initial values:

```text
currentSum = -2
maxSum = -2
```

| Index | Number | Current Sum | Maximum Sum |
|---:|---:|---:|---:|
| 0 | -2 | -2 | -2 |
| 1 | 1 | 1 | 1 |
| 2 | -3 | -2 | 1 |
| 3 | 4 | 4 | 4 |
| 4 | -1 | 3 | 4 |
| 5 | 2 | 5 | 5 |
| 6 | 1 | 6 | 6 |
| 7 | -5 | 1 | 6 |
| 8 | 4 | 5 | 6 |

Final Answer:

```text
6
```

Maximum subarray: `[4, -1, 2, 1]`

### Optimized Code Logic

```text
currentSum = nums[0]
maxSum = nums[0]

for i = 1 to n-1:

    currentSum = max(nums[i], currentSum + nums[i])

    maxSum = max(maxSum, currentSum)

return maxSum
```

### Complexity Analysis

- **Time Complexity:** O(n) – Only one traversal of the array.
- **Space Complexity:** O(1) – Only two variables are maintained.

---

## Approach Comparison

| Criteria | Brute Force | Improved Brute Force | Kadane's Algorithm |
|---|---|---|---|
| Technique | Generate subarrays | Running sum | Greedy / DP |
| Time | O(n³) | O(n²) | O(n) |
| Space | O(1) | O(1) | O(1) |
| Recommended | No | Better | Yes |

---

## Important Concepts to Remember

1. **Subarray:** A contiguous portion of an array.
2. **Kadane's Algorithm:** Finds the maximum sum of a contiguous subarray in O(n).
3. **Greedy Choice:** Decide whether to extend the existing subarray or start a new one.
4. **Dynamic Programming:** The best subarray sum ending at the current position depends on the best sum ending at the previous position.

### Important Interview Questions

**Q1. What is Kadane's Algorithm?**

An algorithm that finds the maximum sum of a contiguous subarray in linear time using a running sum.

**Q2. Why do we use `max(nums[i], currentSum + nums[i])`?**

Because we have two choices:
- Start a new subarray at the current element.
- Extend the previous subarray.

We choose the option with the larger sum.

**Q3. Why initialize `maxSum` with `nums[0]` instead of 0?**

Because the array can contain only negative numbers.

For example:

```text
nums = [-5, -2, -8]
```

The correct answer is `-2`, not `0`, because the subarray must be non-empty.

**Q4. Is Kadane's Algorithm Greedy or Dynamic Programming?**

It can be explained using both perspectives:
- Greedy: Discard a negative running contribution when starting a new subarray is better.
- Dynamic Programming: Maintain the optimal subarray sum ending at each position.

**Q5. What is the difference between a subarray and a subsequence?**

- Subarray: Elements must be contiguous.
- Subsequence: Elements need not be contiguous, but their relative order must be maintained.

Example:

```text
Array = [1, 2, 3, 4]

Subarray: [2, 3]
Subsequence: [1, 3, 4]
```

---

## Key Takeaway

The most important observation:

**At every position, either extend the previous subarray or start a new subarray.**

\[
currentSum = \max(nums[i], currentSum + nums[i])
\]

\[
maxSum = \max(maxSum, currentSum)
\]

**Pattern:** Array + Kadane's Algorithm + Dynamic Programming

**LeetCode:** 53 – Maximum Subarray

**Difficulty:** Medium