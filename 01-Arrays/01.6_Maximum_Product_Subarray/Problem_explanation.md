# Maximum Product Subarray

**Difficulty:** Medium

**Topic:** Arrays, Dynamic Programming

**Pattern:** Kadane's Algorithm Variation

---

## 1. Problem Statement

Given an integer array `nums`, find a contiguous non-empty subarray that has the largest product, and return the product.

A subarray is a continuous portion of an array.

### Example 1

**Input:**
```text
nums = [2, 3, -2, 4]
```

**Output:**
```text
6
```

**Explanation:** The subarray `[2, 3]` has the maximum product.

### Example 2

**Input:**
```text
nums = [-2, 0, -1]
```

**Output:**
```text
0
```

**Explanation:** The subarray `[0]` has the maximum product.

### Example 3

**Input:**
```text
nums = [-2, 3, -4]
```

**Output:**
```text
24
```

**Explanation:** The entire subarray `[-2, 3, -4]` has the maximum product.

---

## 2. How to Think About This Problem

### Step 1: Understand what is being asked

We need to find a continuous subarray whose multiplication result is maximum.

Unlike the Maximum Subarray Sum problem, where we add elements, here we multiply them.

Initially, we might think about generating all possible subarrays and calculating their products.

But this approach is inefficient.

### Step 2: Identify the tricky part

Consider:

```text
nums = [-2, 3, -4]
```

After processing `[-2, 3]`:

- Maximum product = 3
- Minimum product = -6

When we multiply by `-4`:

- `3 * -4 = -12`
- `-6 * -4 = 24`

The minimum product becomes the maximum product!

**Key observation:** Multiplying a negative number by another negative number can turn a minimum product into a maximum product.

### Step 3: Derive the solution

We need to maintain two values:

1. `maxCurrent`: Maximum product of a subarray ending at the current index.
2. `minCurrent`: Minimum product of a subarray ending at the current index.

Why?

Because a negative number can reverse the ordering of products.

### Step 4: Identify the possibilities

For every new element, we have three possibilities:

1. Start a new subarray from the current element.
2. Extend the previous maximum product.
3. Extend the previous minimum product.

We calculate both the maximum and minimum among these possibilities.

This allows us to solve the problem in a single traversal.

---

## 3. Approach 1: Brute Force

### Idea

Generate every possible contiguous subarray and calculate its product.

### Algorithm

1. Initialize `maxProduct` with the first element.
2. Use an outer loop to select the starting index.
3. Initialize `product = 1` for each starting index.
4. Use an inner loop to select the ending index.
5. Multiply each element with the running product.
6. Update `maxProduct` whenever a larger product is found.
7. Return `maxProduct`.

### Complexity Analysis

- Time Complexity: O(n²)
- Space Complexity: O(1)

**Limitation:** This approach takes quadratic time and is inefficient for large arrays.

---

## 4. Approach 2: Optimized Approach (Dynamic Programming)

### Idea

Maintain the maximum and minimum products ending at the current index instead of generating every possible subarray.

### Variables Required

| Variable | Purpose |
|---|---|
| `maxCurrent` | Maximum product ending at the current index |
| `minCurrent` | Minimum product ending at the current index |
| `result` | Overall maximum product found so far |
| `tempMax` | Stores the previous maximum before updating |

### Algorithm

1. Initialize `maxCurrent`, `minCurrent`, and `result` with the first element.
2. Traverse the array starting from index 1.
3. For every element:
   - Store the previous `maxCurrent` in `tempMax`.
   - Calculate the new maximum product using the current element, previous maximum, and previous minimum.
   - Calculate the new minimum product using the same three possibilities.
4. Update the overall result by comparing it with the new maximum product.
5. Continue until the array ends.
6. Return the overall maximum product.

### Mathematical Representation

Let the current element be `num`.

**Maximum product:**

```text
maxCurrent = MAX(
    num,
    num * previousMax,
    num * previousMin
)
```

**Minimum product:**

```text
minCurrent = MIN(
    num,
    num * previousMax,
    num * previousMin
)
```

**Overall result:**

```text
result = MAX(result, maxCurrent)
```

Both calculations must use the previous maximum and minimum values.

---

## 5. Pseudocode (Optimized Approach)

```text
FUNCTION maxProductSubarray(nums):

    maxCurrent = nums[0]
    minCurrent = nums[0]
    result = nums[0]

    FOR i = 1 TO length(nums) - 1:

        num = nums[i]

        // Store previous maximum
        tempMax = maxCurrent

        // Calculate new maximum product
        maxCurrent = MAX(
            num,
            num * maxCurrent,
            num * minCurrent
        )

        // Calculate new minimum product
        minCurrent = MIN(
            num,
            num * tempMax,
            num * minCurrent
        )

        // Update overall maximum
        result = MAX(result, maxCurrent)

    RETURN result
```

### Pseudocode Explanation

1. **Initialization:** Initialize maximum, minimum, and result with the first element.
2. **Iteration:** Process every remaining element.
3. **Store previous maximum:** Save the previous maximum before updating it.
4. **Update maximum:** Select the largest among the three possible products.
5. **Update minimum:** Select the smallest among the three possible products.
6. **Update result:** Track the overall maximum product.
7. **Return:** Return the final maximum product.

---

## 6. Dry Run

**Input:**

```text
nums = [-2, 3, -4]
```

### Initialization

```text
maxCurrent = -2
minCurrent = -2
result = -2
```

### Iteration 1: Current element = 3

Previous values:

```text
maxCurrent = -2
minCurrent = -2
```

Calculate:

```text
tempMax = -2

maxCurrent = MAX(3, -6, -6)
           = 3

minCurrent = MIN(3, -6, -6)
           = -6

result = MAX(-2, 3)
       = 3
```

### Iteration 2: Current element = -4

Previous values:

```text
maxCurrent = 3
minCurrent = -6
```

Calculate:

```text
tempMax = 3

maxCurrent = MAX(-4, -12, 24)
           = 24

minCurrent = MIN(-4, -12, 24)
           = -12

result = MAX(3, 24)
       = 24
```

### Dry Run Summary

| Current Element | maxCurrent | minCurrent | result |
|---:|---:|---:|---:|
| -2 | -2 | -2 | -2 |
| 3 | 3 | -6 | 3 |
| -4 | 24 | -12 | 24 |

**Final Output:**

```text
24
```

---

## 7. Understanding the Role of Zero

Consider:

```text
nums = [2, 3, 0, -2, -4]
```

Zero makes the product of any subarray containing it equal to zero.

When zero is encountered:

- Maximum product becomes zero.
- Minimum product becomes zero.

For the next element, the algorithm can start a new subarray.

The algorithm handles this naturally without requiring a separate zero-handling condition.

---

## 8. Complexity Analysis

| Approach | Time Complexity | Space Complexity |
|---|---|---|
| Brute Force | O(n²) | O(1) |
| Dynamic Programming | O(n) | O(1) |

### Why is the optimized approach O(n)?

We traverse the array exactly once.

For every element, we perform a constant number of multiplication and comparison operations.

Therefore:

- Time Complexity: O(n)
- Auxiliary Space Complexity: O(1)

---

## 9. Important Edge Cases

| Input | Expected Output | Reason |
|---|---:|---|
| `[2, 3, -2, 4]` | 6 | Maximum positive product |
| `[-2, 0, -1]` | 0 | Zero is the maximum |
| `[-2, 3, -4]` | 24 | Two negative numbers produce positive |
| `[-2]` | -2 | Single-element array |
| `[-2, -3, -4]` | 12 | Maximum product from two negatives |
| `[0, 0, 0]` | 0 | All elements are zero |
| `[-1, -2, -3, 0]` | 6 | Maximum product before zero |

---

## 10. Key Takeaways

1. Multiplication behaves differently from addition because negative numbers can reverse the sign.
2. Tracking only the maximum product is insufficient.
3. Always maintain both maximum and minimum products ending at the current index.
4. Save the previous maximum before updating the variables.
5. Zero is handled naturally by the same algorithm.
6. The optimized solution uses Dynamic Programming with O(n) time and O(1) auxiliary space.

### Interview Learning

The most important thing is understanding how to derive the solution rather than memorizing the formula.

Whenever you encounter an array problem involving multiplication and negative numbers, consider whether tracking both maximum and minimum intermediate results can help.

**Final Optimized Complexity: O(n) Time | O(1) Space**