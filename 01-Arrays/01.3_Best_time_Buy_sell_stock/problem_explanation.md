# Best Time to Buy and Sell Stock

## Problem Statement

You are given an array `prices` where `prices[i]` represents the price of a stock on the `i-th` day.

You want to maximize your profit by choosing **one day to buy one stock and a different day in the future to sell that stock**.

Return the maximum profit you can achieve.

If you cannot make any profit, return `0`.

### Example 1

**Input:**
```text
prices = [7, 1, 5, 3, 6, 4]
```

**Output:**
```text
5
```

**Explanation:**

- Buy the stock on day 2 at price `1`.
- Sell the stock on day 5 at price `6`.
- Profit = `6 - 1 = 5`.

### Example 2

**Input:**
```text
prices = [7, 6, 4, 3, 1]
```

**Output:**
```text
0
```

**Explanation:**

The stock price continuously decreases. No profitable transaction is possible, so return `0`.

### Example 3

**Input:**
```text
prices = [2, 4, 1]
```

**Output:**
```text
2
```

**Explanation:**

Buy at `2` and sell at `4`.

Profit = `4 - 2 = 2`.

---

## Approach 1: Brute Force

### Algorithm

Try every possible combination of buying and selling days.

1. Use an outer loop to select the buying day.
2. Use an inner loop to select the selling day.
3. Ensure the selling day comes after the buying day.
4. Calculate the profit: `prices[j] - prices[i]`.
5. Update the maximum profit whenever a higher profit is found.
6. Return the maximum profit.

### Code Logic

```text
maxProfit = 0

for i = 0 to n-1:
    for j = i+1 to n-1:
        profit = prices[j] - prices[i]
        maxProfit = max(maxProfit, profit)

return maxProfit
```

### Dry Run

Input:
```text
prices = [7, 1, 5, 3, 6, 4]
```

Try all possible buy and sell combinations:

| Buy Price | Sell Price | Profit |
|---:|---:|---:|
| 7 | 1 | -6 |
| 7 | 5 | -2 |
| 7 | 3 | -4 |
| 7 | 6 | -1 |
| 7 | 4 | -3 |
| 1 | 5 | 4 |
| 1 | 3 | 2 |
| 1 | 6 | **5** |
| 1 | 4 | 3 |
| 5 | 3 | -2 |
| 5 | 6 | 1 |
| 5 | 4 | -1 |
| 3 | 6 | 3 |
| 3 | 4 | 1 |
| 6 | 4 | -2 |

Maximum profit = `5`.

### Complexity Analysis

- **Time Complexity:** O(n²) – Two nested loops check all valid buy-sell combinations.
- **Space Complexity:** O(1) – Only a few variables are used.

---

## Approach 2: Optimized Approach (One Pass / Greedy)

### Intuition

Instead of checking every possible combination, we can solve the problem in a single traversal.

The key observation is:

**To maximize profit, we should buy at the lowest price seen so far and sell at a higher price in the future.**

We maintain two variables:

1. `minPrice` – The minimum stock price encountered so far.
2. `maxProfit` – The maximum profit achievable so far.

### Algorithm

1. Initialize `minPrice` with infinity.
2. Initialize `maxProfit = 0`.
3. Traverse the prices array.
4. For every price:
   - If the current price is lower than `minPrice`, update `minPrice`.
   - Otherwise, calculate the profit by selling at the current price.
   - Update `maxProfit` if the current profit is higher.
5. Return `maxProfit`.

### Dry Run

Input:
```text
prices = [7, 1, 5, 3, 6, 4]
```

Initial values:
```text
minPrice = infinity
maxProfit = 0
```

| Day | Price | Min Price | Current Profit | Max Profit |
|---:|---:|---:|---:|---:|
| 1 | 7 | 7 | 0 | 0 |
| 2 | 1 | 1 | 0 | 0 |
| 3 | 5 | 1 | 4 | 4 |
| 4 | 3 | 1 | 2 | 4 |
| 5 | 6 | 1 | 5 | 5 |
| 6 | 4 | 1 | 3 | 5 |

Final Answer:
```text
5
```

### Optimized Code Logic

```text
minPrice = infinity
maxProfit = 0

for price in prices:

    if price < minPrice:
        minPrice = price

    else:
        profit = price - minPrice
        maxProfit = max(maxProfit, profit)

return maxProfit
```

### Complexity Analysis

- **Time Complexity:** O(n) – We traverse the array only once.
- **Space Complexity:** O(1) – We use only two variables.

---

## Approach Comparison

| Criteria | Brute Force | Optimized |
|---|---|---|
| Technique | Nested loops | Greedy |
| Time Complexity | O(n²) | O(n) |
| Space Complexity | O(1) | O(1) |
| Array Traversals | Multiple | Single |
| Recommended | No | Yes |

---

## Important Concepts to Remember

1. **Greedy Algorithm:** Make the best decision using the minimum price encountered so far.
2. **Array Traversal:** Process elements sequentially.
3. **Running Minimum:** Maintain the smallest value seen so far.
4. **Maximum Profit:** Update the answer whenever a better selling opportunity appears.

### Important Interview Questions

**Q1. Why do we update `minPrice` before calculating profit?**

Because the current price might be the cheapest buying opportunity. We want to maintain the minimum price encountered up to the current day.

**Q2. Why can't we buy and sell on the same day?**

The problem requires buying and selling on different days. The algorithm naturally handles this because a newly discovered minimum price gives zero profit on that day.

**Q3. Why do we initialize `maxProfit = 0`?**

Because if all prices decrease, no profitable transaction is possible. The answer should be zero rather than a negative profit.

**Q4. Why is this a Greedy problem?**

At each step, we maintain the best buying price available in the past and evaluate selling at the current price. This gives the optimal answer in one traversal.

---

## Key Takeaway

The most important observation is:

**Maximum Profit = Current Selling Price - Minimum Buying Price Before or On the Current Day.**

Instead of checking every pair, maintain the minimum price and calculate profit in one pass.

**Pattern:** Array + Greedy + Running Minimum

**LeetCode:** 121 – Best Time to Buy and Sell Stock

**Difficulty:** Easy