# Product of Array Except Self

**LeetCode:** 238  
**Difficulty:** Medium  
**Pattern:** Array + Prefix Product + Suffix Product

## Problem Statement

Given an integer array `nums`, return an array `answer` such that `answer[i]` is equal to the product of all elements of `nums` except `nums[i]`.

**Constraints:**
- Do not use division.
- Solve the problem in O(n) time complexity.
- The output array does not count as extra space for space complexity analysis.

### Example 1

**Input:**
```text
nums = [1, 2, 3, 4]
```

**Output:**
```text
[24, 12, 8, 6]
```

**Explanation:**

- Index 0: 2 × 3 × 4 = 24
- Index 1: 1 × 3 × 4 = 12
- Index 2: 1 × 2 × 4 = 8
- Index 3: 1 × 2 × 3 = 6

### Example 2

**Input:**
```text
nums = [-1, 1, 0, -3, 3]
```

**Output:**
```text
[0, 0, 9, 0, 0]
```

**Explanation:**

The product of all elements except the element at index 2 is:

`(-1) × 1 × (-3) × 3 = 9`

For all other indices, the product contains zero.

---

## Approach 1: Brute Force

### Intuition

For every element, calculate the product of all other elements in the array.

We skip the current element while calculating the product.

### Algorithm

1. Create an answer array of size n.
2. Use an outer loop to select the current index `i`.
3. Initialize `product = 1`.
4. Use an inner loop to traverse the entire array.
5. Multiply all elements except the element at index `i`.
6. Store the result in `answer[i]`.
7. Return the answer array.

### Pseudocode

```text
for i = 0 to n-1:

    product = 1

    for j = 0 to n-1:

        if i != j:
            product *= nums[j]

    answer[i] = product

return answer
```

### Dry Run

Input:

```text
nums = [1, 2, 3, 4]
```

| Index | Excluded Element | Calculation | Answer |
|---:|---:|---|---:|
| 0 | 1 | 2 × 3 × 4 | 24 |
| 1 | 2 | 1 × 3 × 4 | 12 |
| 2 | 3 | 1 × 2 × 4 | 8 |
| 3 | 4 | 1 × 2 × 3 | 6 |

Output:

```text
[24, 12, 8, 6]
```

### Complexity Analysis

- **Time Complexity:** O(n²) – Two nested loops.
- **Space Complexity:** O(1) auxiliary space, excluding the output array.

---

## Approach 2: Prefix Array + Suffix Array (Three Arrays)

### Intuition

Instead of repeatedly calculating the product of all other elements, divide the calculation into two parts:

1. Prefix Product: Product of all elements to the left of the current index.
2. Suffix Product: Product of all elements to the right of the current index.

Then:

```text
answer[i] = prefix[i] * suffix[i]
```

We maintain three arrays:

- `prefix[]`
- `suffix[]`
- `answer[]`

### Understanding Prefix and Suffix

Consider:

```text
nums = [1, 2, 3, 4]
```

**Step 1: Calculate Prefix Product**

Prefix represents the product of all elements before the current index.

```text
Index:   0   1   2   3
Nums:    1   2   3   4
Prefix:  1   1   2   6
```

Explanation:

- Index 0: No elements on the left → 1
- Index 1: 1 → 1
- Index 2: 1 × 2 → 2
- Index 3: 1 × 2 × 3 → 6

**Step 2: Calculate Suffix Product**

Suffix represents the product of all elements after the current index.

```text
Index:   0   1   2   3
Nums:    1   2   3   4
Suffix:  24  12  4   1
```

Explanation:

- Index 0: 2 × 3 × 4 → 24
- Index 1: 3 × 4 → 12
- Index 2: 4 → 4
- Index 3: No elements on the right → 1

**Step 3: Calculate Answer**

```text
Prefix:  [1, 1, 2, 6]
Suffix:  [24, 12, 4, 1]

Answer:  [24, 12, 8, 6]
```

### Algorithm

1. Create three arrays: `prefix`, `suffix`, and `answer`.
2. Initialize `prefix[0] = 1`.
3. Calculate prefix products from left to right.
4. Initialize `suffix[n-1] = 1`.
5. Calculate suffix products from right to left.
6. Multiply corresponding prefix and suffix values.
7. Store the result in `answer`.
8. Return `answer`.

### Pseudocode

```text
prefix[0] = 1

for i = 1 to n-1:
    prefix[i] = prefix[i-1] * nums[i-1]


suffix[n-1] = 1

for i = n-2 down to 0:
    suffix[i] = suffix[i+1] * nums[i+1]


for i = 0 to n-1:
    answer[i] = prefix[i] * suffix[i]

return answer
```

### Dry Run

Input:

```text
nums = [1, 2, 3, 4]
```

**Prefix calculation:**

| Index | Calculation | Prefix |
|---:|---|---:|
| 0 | No left element | 1 |
| 1 | 1 × 1 | 1 |
| 2 | 1 × 2 | 2 |
| 3 | 2 × 3 | 6 |

```text
prefix = [1, 1, 2, 6]
```

**Suffix calculation:**

| Index | Calculation | Suffix |
|---:|---|---:|
| 3 | No right element | 1 |
| 2 | 1 × 4 | 4 |
| 1 | 4 × 3 | 12 |
| 0 | 12 × 2 | 24 |

```text
suffix = [24, 12, 4, 1]
```

**Final answer calculation:**

| Index | Prefix | Suffix | Answer |
|---:|---:|---:|---:|
| 0 | 1 | 24 | 24 |
| 1 | 1 | 12 | 12 |
| 2 | 2 | 4 | 8 |
| 3 | 6 | 1 | 6 |

Output:

```text
[24, 12, 8, 6]
```

### Complexity Analysis

- **Time Complexity:** O(n) – Three linear traversals.
- **Space Complexity:** O(n) – Three arrays are used. More precisely, O(n) auxiliary space for the prefix and suffix arrays, excluding the output array.

---

## Approach 3: Space Optimized (One Output Array)

### Intuition

In Approach 2, we use separate prefix and suffix arrays.

But do we really need them?

**No.**

We can store prefix products directly inside the output array and maintain the suffix product using a single variable.

This reduces auxiliary space from O(n) to O(1).

We maintain:

- `answer[]` – Stores prefix products initially and final answers eventually.
- `prefix` – Tracks the running prefix product.
- `suffix` – Tracks the running suffix product.

### Algorithm

**Step 1: Calculate Prefix Products**

1. Initialize `prefix = 1`.
2. Traverse from left to right.
3. Store the current prefix in `answer[i]`.
4. Update prefix by multiplying it with `nums[i]`.

**Step 2: Calculate Suffix Products**

1. Initialize `suffix = 1`.
2. Traverse from right to left.
3. Multiply `answer[i]` by the current suffix.
4. Update suffix by multiplying it with `nums[i]`.

5. Return the answer array.

### Pseudocode

```text
prefix = 1

for i = 0 to n-1:

    answer[i] = prefix

    prefix *= nums[i]


suffix = 1

for i = n-1 down to 0:

    answer[i] *= suffix

    suffix *= nums[i]


return answer
```

### Dry Run

Input:

```text
nums = [1, 2, 3, 4]
```

**Step 1: Left-to-right traversal**

Initially:

```text
prefix = 1
answer = [0, 0, 0, 0]
```

| Index | Prefix Before Update | answer[i] | Prefix After Update |
|---:|---:|---:|---:|
| 0 | 1 | 1 | 1 |
| 1 | 1 | 1 | 2 |
| 2 | 2 | 2 | 6 |
| 3 | 6 | 6 | 24 |

After the first traversal:

```text
answer = [1, 1, 2, 6]
```

These values represent the prefix products.

**Step 2: Right-to-left traversal**

Initially:

```text
suffix = 1
answer = [1, 1, 2, 6]
```

| Index | Suffix Before Update | answer[i] After Multiplication | Suffix After Update |
|---:|---:|---:|---:|
| 3 | 1 | 6 | 4 |
| 2 | 4 | 8 | 12 |
| 1 | 12 | 12 | 24 |
| 0 | 24 | 24 | 24 |

Final output:

```text
[24, 12, 8, 6]
```

### Why Does This Work?

Consider index 2:

```text
nums = [1, 2, 3, 4]

answer[2] = 2
suffix = 4
```

Here:

- `answer[2]` already contains the product of elements on the left: 1 × 2 = 2.
- `suffix` contains the product of elements on the right: 4.

Therefore:

```text
answer[2] = 2 × 4 = 8
```

The current element `3` is never included in either product.

### Complexity Analysis

- **Time Complexity:** O(n) – Two linear traversals.
- **Space Complexity:** O(1) auxiliary space, excluding the output array.

---

## Approach Comparison

| Criteria | Approach 1 | Approach 2 | Approach 3 |
|---|---|---|---|
| Technique | Brute Force | Prefix + Suffix | Optimized Prefix + Suffix |
| Arrays Used | Output | 3 | 1 |
| Time | O(n²) | O(n) | O(n) |
| Auxiliary Space | O(1) | O(n) | O(1) |
| Division | No | No | No |
| Recommended | No | Good | Yes |

---

## Important Concepts to Remember

1. **Prefix Product:** Product of all elements before the current index.
2. **Suffix Product:** Product of all elements after the current index.
3. **Multiplicative Identity:** 1 is used when there are no elements on one side.
4. **Space Optimization:** Reuse the output array instead of maintaining separate prefix and suffix arrays.
5. **Zero Handling:** The prefix/suffix approach naturally handles zero without special conditions.

### Important Interview Questions

**Q1. Why can't we use division?**

The problem explicitly prohibits division. Division also creates problems when the array contains zero.

**Q2. Why do we initialize prefix and suffix with 1?**

Because 1 is the multiplicative identity. Multiplying by 1 does not change the product.

**Q3. How does this solution handle zeros?**

Example:

```text
nums = [1, 2, 0, 4]
```

Output:

```text
[0, 0, 8, 0]
```

The algorithm naturally handles zero through multiplication.

**Q4. Why do we traverse the array twice in Approach 3?**

- First traversal calculates prefix products.
- Second traversal calculates suffix products and combines them with the prefix products.

**Q5. What is the difference between Approach 2 and Approach 3?**

Approach 2 maintains separate prefix and suffix arrays.

Approach 3 stores prefix products directly in the output array and calculates suffix products using one variable.

Both have O(n) time complexity, but Approach 3 uses O(1) auxiliary space.

---

## Key Takeaway

The central formula is:

```text
answer[i] = prefix[i] * suffix[i]
```

The optimization is to avoid storing prefix and suffix arrays separately.

**Final recommended approach:** Approach 3 – One Output Array + Two Variables.

**Pattern:** Array + Prefix Product + Suffix Product