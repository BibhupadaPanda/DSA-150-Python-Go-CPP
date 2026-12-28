def maxProductsubarray(nums:list[int])->int:
    # The empty array has no subarray, so return 0.
    if not nums:
        return 0

    # Track both the maximum and minimum products ending at the current index.
    # The minimum is needed because multiplying it by a negative number
    # can produce the largest product seen so far.
    max_product=min_product= nums[0]
    result= max_product

    for i in nums[1:]:
        # Save the current maximum before updating it because the update
        # needs the previous minimum as well as the previous maximum.
        temp_max= max_product
        max_product= max(i, max_product*i, min_product*i)
        min_product= min(i, temp_max*i, min_product*i)

        # Keep the largest product encountered across all subarrays.
        result= max(result, max_product)
    return result

if __name__=="__main__":
    nums=[2,3,-2,4]
    print(maxProductsubarray(nums))
    nums=[-2, 3, -4]
    print(maxProductsubarray(nums))
    nums=[-2, 0, -1]
    print(maxProductsubarray(nums))
