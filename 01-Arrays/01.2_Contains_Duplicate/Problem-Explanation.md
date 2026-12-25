# 02. Contains Duplicate

## 1. Problem Statement

**LeetCode:** [217. Contains Duplicate](https://leetcode.com/problems/contains-duplicate/)

Given an integer array `nums`, return `true` if any value appears at least twice in the array, and return `false` if every element is distinct.

### Example 1

**Input:**
```text
nums = [1, 2, 3, 1]
```

**Output:**
```text
true
```

**Explanation:** The element `1` appears twice.

### Example 2

**Input:**
```text
nums = [1, 2, 3, 4]
```

**Output:**
```text
false
```

**Explanation:** Every element appears exactly once.

### Example 3

**Input:**
```text
nums = [1, 1, 1, 3, 3, 4, 3, 2, 4, 2]
```

**Output:**
```text
true
```

**Explanation:** Multiple elements appear more than once.

---

## 2. Approach 1: Brute Force

### Idea

Compare every element with every element after it.

If any two elements are equal, a duplicate exists.

### Algorithm

1. Start with the first element.
2. Compare it with every element that comes after it.
3. If a matching element is found, return `true`.
4. Repeat for all elements.
5. If no duplicate is found, return `false`.

### Code Logic

```text
for i = 0 to n-1:
    for j = i+1 to n-1:
        if nums[i] == nums[j]:
            return true

return false
```

### Dry Run

Input:
```text
nums = [1, 2, 3, 1]
```

| i | j | Comparison | Result |
|---|---|---|---|
| 0 | 1 | 1 == 2 | False |
| 0 | 2 | 1 == 3 | False |
| 0 | 3 | 1 == 1 | True |

A duplicate is found. Return `true`.

### Complexity Analysis

- **Time Complexity:** O(n²) – Two nested loops compare pairs of elements.
- **Space Complexity:** O(1) – No additional data structure is used.

---

## 3. Approach 2: Sorting

### Idea

Sort the array first. After sorting, duplicate elements will be adjacent.

Compare each element with its next element.

### Algorithm

1. Sort the array.
2. Traverse the sorted array.
3. Compare `nums[i]` with `nums[i-1]`.
4. If they are equal, return `true`.
5. If no adjacent duplicates are found, return `false`.

### Code Logic

```text
sort(nums)

for i = 1 to n-1:
    if nums[i] == nums[i-1]:
        return true

return false
```

### Dry Run

Input:
```text
nums = [4, 2, 1, 3, 2]
```

After sorting:
```text
nums = [1, 2, 2, 3, 4]
```

| i | nums[i-1] | nums[i] | Result |
|---|---|---|---|
| 1 | 1 | 2 | Different |
| 2 | 2 | 2 | Duplicate found |

Return `true`.

### Complexity Analysis

- **Time Complexity:** O(n log n) – Sorting takes O(n log n), followed by an O(n) traversal.
- **Space Complexity:** Depends on the sorting implementation; sorting in place generally uses O(log n) auxiliary stack space with typical implementations.

**Note:** Sorting may modify the original array.

---

## 4. Approach 3: Optimized – Hash Set

### Idea

Use a Hash Set to store elements that have already been visited.

A set stores only unique values and supports average O(1) lookup and insertion.

For every element:
- Check whether it already exists in the set.
- If it exists, a duplicate is found. Return `true`.
- Otherwise, insert it into the set.

If the traversal finishes without finding a duplicate, return `false`.

### Algorithm

1. Create an empty Hash Set.
2. Traverse the array.
3. Check whether the current element exists in the set.
4. If it exists, return `true`.
5. Otherwise, insert the element into the set.
6. Return `false` after processing all elements.

### Pseudocode

```text
seen = empty set

for num in nums:
    if num exists in seen:
        return true

    insert num into seen

return false
```

### Dry Run

Input:
```text
nums = [1, 2, 3, 1]
```

Initially:
```text
seen = {}
```

| Step | Current Element | Set Before Check | Action | Set After Action |
|---|---|---|---|---|
| 1 | 1 | {} | Insert 1 | {1} |
| 2 | 2 | {1} | Insert 2 | {1, 2} |
| 3 | 3 | {1, 2} | Insert 3 | {1, 2, 3} |
| 4 | 1 | {1, 2, 3} | Already exists | Return true |

**Final Output:**
```text
true
```

### Complexity Analysis

- **Time Complexity:** O(n) average – Each element is checked and inserted into the Hash Set in average O(1) time.
- **Space Complexity:** O(n) – In the worst case, all elements are unique and stored in the set.

---

## 5. Approach Comparison

| Approach | Time Complexity | Space Complexity | Modifies Input? |
|---|---|---|---|
| Brute Force | O(n²) | O(1) | No |
| Sorting | O(n log n) | Depends on sort | Yes |
| Hash Set | O(n) average | O(n) | No |

**Recommended approach:** Hash Set.

It provides the best average time complexity and does not modify the original array.

---

## 6. Important Interview Concepts

1. **Hash Set:** A data structure that stores unique elements.
2. **Duplicate Detection:** Check whether an element has already been visited.
3. **Hashing:** Enables average O(1) lookup and insertion.
4. **Sorting:** An alternative approach that makes duplicates adjacent.
5. **Space-Time Trade-off:** Hash Set uses additional memory to improve execution time.

### Common Edge Cases

| Input | Expected Output | Reason |
|---|---|---|
| `[]` | false | Empty array |
| `[1]` | false | Only one element |
| `[1, 1]` | true | Two identical elements |
| `[1, 2, 3, 4]` | false | All elements distinct |
| `[-1, -1, 0, 2]` | true | Negative duplicate |
| `[0, 0, 0]` | true | Multiple occurrences |

---

## 7. Key Takeaway

The central idea is to remember which elements have already been visited.

Instead of comparing every pair using nested loops, a Hash Set lets us detect duplicates efficiently.

**Remember:**
- Two Sum → Hash Map (store value and index).
- Contains Duplicate → Hash Set (store visited values).

Both problems demonstrate how hashing can reduce time complexity from O(n²) to O(n) average.
