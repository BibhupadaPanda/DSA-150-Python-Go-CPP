def contains_duplicate(nums):
    #set to store seen numbers as set contains unique elements only
    seen=set()
    for num in nums:
        if num in seen:
            return True
        seen.add(num)
    return False

if __name__ == "__main__":

    nums = [1, 2, 3, 4, 5]
    print(contains_duplicate(nums))  # Output: False

    nums = [1, 2, 3, 4, 5, 1]
    print(contains_duplicate(nums))  # Output: True

