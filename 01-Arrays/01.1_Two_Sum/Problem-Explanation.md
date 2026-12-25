# 001. Two Sum

**Difficulty:** Easy  
**Topic:** Array, Hashing  
**Problem Source:** [LeetCode – Two Sum](https://leetcode.com/problems/two-sum/)  
**Companies:** Commonly asked in Software Engineering interviews

---

## 1. Problem Statement

Given an array of integers `nums` and an integer `target`, return the **indices of the two numbers** such that they add up to the target.

### Constraints

- Each input has exactly one solution.
- You cannot use the same element twice.
- You may return the answer in any order.

---

## 2. Examples

### Example 1

**Input:**
```text
nums = [2, 7, 11, 15]
target = 9
```

**Output:**
```text
[0, 1]
```

**Explanation:**

`nums[0] + nums[1] = 2 + 7 = 9`

### Example 2

**Input:**
```text
nums = [3, 2, 4]
target = 6
```

**Output:**
```text
[1, 2]
```

**Explanation:**

`nums[1] + nums[2] = 2 + 4 = 6`

### Example 3

**Input:**
```text
nums = [3, 3]
target = 6
```

**Output:**
```text
[0, 1]
```

**Explanation:**

Both elements have the value `3`, but they are at different indices.

---

## 3. Approach 1 – Brute Force

### Idea

Check every possible pair of elements using two nested loops.

For each element at index `i`, check all subsequent elements at index `j`.

If their sum equals the target, return their indices.

### Algorithm

1. Initialize the array size `n`.
2. Start the outer loop from index `0`.
3. Start the inner loop from `i + 1`.
4. Check whether `nums[i] + nums[j] == target`.
5. If true, return `[i, j]`.
6. If no pair is found, return an empty array.

### Pseudocode

```text
function twoSum(nums, target):

    n = length(nums)

    for i = 0 to n-1:
        for j = i+1 to n-1:

            if nums[i] + nums[j] == target:
                return [i, j]

    return []
```

### Dry Run

**Input:**
```text
nums = [2, 7, 11, 15]
target = 9
```

| i | j | nums[i] | nums[j] | Sum | Result |
|---|---|---:|---:|---:|---|
| 0 | 1 | 2 | 7 | 9 | Found |

Since the sum equals the target, return `[0, 1]`.

### Complexity Analysis

- **Time Complexity:** O(n²) – Two nested loops may examine every possible pair.
- **Space Complexity:** O(1) – No additional data structure is required.

---

## 4. Approach 2 – Optimized Using Hash Map

### Idea

Instead of checking every possible pair, use a hash map to remember previously visited numbers and their indices.

For every current number, calculate the number required to complete the target.

**Formula:**

```text
complement = target - current_number
```

Check whether this complement already exists in the hash map.

- If it exists, we have found the answer.
- Otherwise, store the current number and its index in the hash map.

### Algorithm

1. Create an empty hash map named `seen`.
2. Traverse the array from left to right.
3. For every element:
   - Calculate `complement = target - nums[i]`.
   - Check whether the complement exists in `seen`.
   - If it exists, return `[seen[complement], i]`.
   - Otherwise, insert `nums[i]` and its index into `seen`.
4. Return an empty array if no pair is found.

### Pseudocode

```text
function twoSum(nums, target):

    seen = empty hash map

    for i = 0 to n-1:

        complement = target - nums[i]

        if complement exists in seen:
            return [seen[complement], i]

        seen[nums[i]] = i

    return []
```

### Dry Run

**Input:**
```text
nums = [2, 7, 11, 15]
target = 9
```

Initially:

```text
seen = {}
```

| Step | Index | Current Number | Complement | Hash Map Before Lookup | Action |
|---|---:|---:|---:|---|---|
| 1 | 0 | 2 | 7 | `{}` | 7 not found. Store `2: 0` |
| 2 | 1 | 7 | 2 | `{2: 0}` | 2 found. Return `[0, 1]` |

**Final Output:**
```text
[0, 1]
```

### Why Does This Work?

Suppose the target is `9` and the current number is `7`.

```text
complement = 9 - 7
           = 2
```

We need the number `2` to complete the target.

Since `2` was already visited and stored at index `0`, we immediately return indices `[0, 1]`.

### Important Observation

We check whether the complement exists **before inserting the current number**.

This prevents using the same array element twice.

It also handles duplicate values correctly.

For example:

```text
nums = [3, 3]
target = 6
```

- First `3`: complement is `3`, not found. Store `3: 0`.
- Second `3`: complement is `3`, found at index `0`.
- Return `[0, 1]`.

### Complexity Analysis

- **Time Complexity:** O(n) average – Each element is processed once, with average O(1) hash map lookup and insertion.
- **Space Complexity:** O(n) – In the worst case, the hash map stores almost every element.

---

## 5. Approach Comparison

| Parameter | Brute Force | Optimized Hash Map |
|---|---|---|
| Technique | Nested loops | Hashing |
| Time Complexity | O(n²) | O(n) average |
| Space Complexity | O(1) | O(n) |
| Extra Data Structure | None | Hash Map |
| Recommended | No | Yes |

**Key takeaway:** We trade additional space for improved time complexity.

---

## 6. Language Implementations

| Language | File |
|---|---|
| Python | `solution.py` |
| Golang | `solution.go` |
| C++ | `solution.cpp` |

All three implementations use the optimized hash map approach.

---

## 7. Edge Cases to Test

| Test Case | Input | Target | Expected Output |
|---|---|---:|---|
| Normal case | `[2,7,11,15]` | 9 | `[0,1]` |
| Pair at end | `[3,2,4]` | 6 | `[1,2]` |
| Duplicate values | `[3,3]` | 6 | `[0,1]` |
| Negative numbers | `[-1,-2,-3,-4,-5]` | -8 | `[2,4]` |
| Zero values | `[0,4,3,0]` | 0 | `[0,3]` |

---

## 8. Interview Revision Notes

**Pattern:** Array + Hash Map

**Remember these points:**

1. Brute force checks all possible pairs.
2. Hashing avoids repeatedly searching the array.
3. Complement = Target - Current Number.
4. Store numbers as keys and their indices as values.
5. Always check before inserting the current element.
6. Hash map solution takes O(n) average time and O(n) extra space.

### Frequently Asked Follow-up Questions

- Why is a hash map better than nested loops?
- Why do we store indices instead of values?
- How does the solution handle duplicate elements?
- Why must lookup happen before insertion?
- What are the average and worst-case complexities of hash map operations?
- Can this problem be solved using sorting and two pointers? What would change about returning indices?

---

## 9. Completion Checklist

- [ ] Understand the problem statement.
- [ ] Implement brute force independently.
- [ ] Implement optimized solution.
- [ ] Test all edge cases.
- [ ] Explain both approaches without looking at notes.
- [ ] Revisit after 1 day, 3 days, and 7 days.
