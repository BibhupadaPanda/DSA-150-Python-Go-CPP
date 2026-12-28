# Container With Most Water

## Problem Statement

You are given an integer array `height` of length `n`. Each element
represents the height of a vertical line at that index.

Choose two lines that, together with the x-axis, form a container that
holds the maximum amount of water.

Return the maximum water area.

The container's area is:

\[ `\text{Area}`{=tex} = (`\text{right}`{=tex} - `\text{left}`{=tex})
`\times `{=tex}`\min`{=tex}(`\text{height[left]}`{=tex},
`\text{height[right]}`{=tex}) \]

The width is the distance between the two lines. The water level is
limited by the shorter line.

## Example

**Input**

``` text
height = [1,8,6,2,5,4,8,3,7]
```

**Output**

``` text
49
```

The best container is formed by the lines at indices `1` and `8`:

-   Width = `8 - 1 = 7`
-   Limiting height = `min(8, 7) = 7`
-   Area = `7 × 7 = 49`

## Visual Representation

Each `|` represents a vertical line. The selected container is between
indices `1` and `8`.

``` text
Height
 8 |    |                       |
 7 |    |                       |           |
 6 |    |   |                   |           |
 5 |    |   |       |           |           |
 4 |    |   |       |   |       |           |
 3 |    |   |       |   |       |   |       |
 2 |    |   |   |   |   |       |   |       |
 1 | |  |   |   |   |   |       |   |       |
 0 +-----------------------------------------
     0  1   2   3   4   5   6   7   8
        ^                           ^
        left                        right

Selected lines: index 1 (height 8) and index 8 (height 7)
Width = 7, water height = 7, area = 49
```

The shorter line (height `7`) determines the maximum water level. The
extra height of the left line cannot increase the water level.

## Approaches

### 1. Brute Force

Try every possible pair of lines.

For each pair `(i, j)`:

1.  Calculate the width: `j - i`.
2.  Find the limiting height: `min(height[i], height[j])`.
3.  Calculate the area.
4.  Update the maximum area.

**Complexity**

-   Time: `O(n²)` --- all pairs are checked.
-   Space: `O(1)` --- only a few variables are used.

### 2. Optimized: Two Pointers

Use two pointers, one at each end of the array.

1.  Initialize `left = 0` and `right = n - 1`.
2.  Calculate the area between the two lines.
3.  Update the maximum area.
4.  Move the pointer pointing to the shorter line inward.
5.  Repeat while `left < right`.

**Why do we move the shorter line?**

The shorter line limits the water level.

Suppose the left line is shorter:

-   Keeping the left line and moving the right pointer inward makes the
    width smaller.
-   The water height cannot become greater than the current left height.
-   Therefore, this move cannot produce a larger area.
-   Moving the shorter (left) line is the only move that might find a
    taller boundary and improve the area.

The same reasoning applies when the right line is shorter. If both
heights are equal, either pointer can be moved.

## Two-Pointer Visual Walkthrough

For `height = [1,8,6,2,5,4,8,3,7]`:

``` text
Step 1: left = 0, right = 8
        heights = 1 and 7
        area = 8 × 1 = 8
        Move left (the shorter line).

Step 2: left = 1, right = 8
        heights = 8 and 7
        area = 7 × 7 = 49
        Move right (the shorter line).

Step 3: left = 1, right = 7
        heights = 8 and 3
        area = 6 × 3 = 18
        Move right.

Step 4: left = 1, right = 6
        heights = 8 and 8
        area = 5 × 8 = 40
        Heights are equal; this algorithm moves right.

Step 5: left = 1, right = 5
        heights = 8 and 4
        area = 4 × 4 = 16
        Move right.

Step 6: left = 1, right = 4
        heights = 8 and 5
        area = 3 × 5 = 15
        Move right.

Step 7: left = 1, right = 3
        heights = 8 and 2
        area = 2 × 2 = 4
        Move right.

Step 8: left = 1, right = 2
        heights = 8 and 6
        area = 1 × 6 = 6
        Move right. The loop ends because left is no longer less than right.
```

### Dry Run Table

  --------------------------------------------------------------------------------
      Step     Left    Right     Left    Right    Width     Area   Maximum Move
              index    index   height   height                      so far 
  -------- -------- -------- -------- -------- -------- -------- --------- -------
         1        0        8        1        7        8        8         8 Left

         2        1        8        8        7        7       49        49 Right

         3        1        7        8        3        6       18        49 Right

         4        1        6        8        8        5       40        49 Right
                                                                           (tie)

         5        1        5        8        4        4       16        49 Right

         6        1        4        8        5        3       15        49 Right

         7        1        3        8        2        2        4        49 Right

         8        1        2        8        6        1        6        49 Right
  --------------------------------------------------------------------------------

The maximum area found is **49**.

## Pseudocode

``` text
FUNCTION maxArea(height):
    left = 0
    right = length(height) - 1
    best = 0

    WHILE left < right:
        width = right - left
        limitingHeight = MIN(height[left], height[right])
        currentArea = width * limitingHeight

        best = MAX(best, currentArea)

        IF height[left] < height[right]:
            left = left + 1
        ELSE:
            right = right - 1

    RETURN best
```

## Complexity Analysis

  Approach         Time Complexity   Space Complexity
  -------------- ----------------- ------------------
  Brute force              `O(n²)`             `O(1)`
  Two pointers              `O(n)`             `O(1)`

The two-pointer solution is linear because each iteration moves one
pointer inward. Each pointer can move across the array at most `n - 1`
times.

## Edge Cases to Test

  Input             Expected output Reason
  --------------- ----------------- ---------------------------------------------
  `[1,1]`                       `1` Minimum valid array size
  `[1,2]`                       `1` Different heights
  `[0,0]`                       `0` Both heights are zero
  `[0,2,0,4]`                   `2` Zero-height boundaries can limit area
  `[1,100,1]`                   `2` The two outer lines form the best container
  `[100,1,100]`               `200` Equal tall boundaries
  `[4,3,2,1,4]`                `16` Best pair is at both ends
  `[1,2,1]`                     `2` Best pair is the outer lines

## Key Takeaways

-   The shorter boundary always limits the water level.
-   Area depends on both width and limiting height.
-   Moving the taller boundary cannot help while the shorter boundary
    stays fixed.
-   Two pointers reduce the time complexity from `O(n²)` to `O(n)`.
-   The array is not modified; only the `left` and `right` indices move.

## Related Concepts

-   Two Pointers
-   Greedy reasoning
-   Array traversal
-   Optimization from brute force
