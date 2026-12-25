# TWO SUM optimized solution
def two_sum(nums,target):
    # hashmap as pyhton dictionary for numbers and indices who are already seen, where numbers are keys and indices are values
    seen={}
    len_num=len(nums)
    for i in range(len_num):
        #calculate the complement of visited/current number
        complement= target-nums[i]

        #check if complement is already in the hashmap/dict
        if complement in seen:
            return [seen[complement],i]

        #if not found, add the current number and its index to the hashmap/dict
        seen[nums[i]]=i
    

if __name__=="__main__":
    nums=[2,7,11,15]
    target=9
    print(two_sum(nums,target))

        
