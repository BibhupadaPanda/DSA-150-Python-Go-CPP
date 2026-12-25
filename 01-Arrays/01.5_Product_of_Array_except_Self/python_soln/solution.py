def Product_array_except_self(nums: list[int])->list[int]:
    prefix,suffix=1,1
    n=len(nums)
    ans=[]
    for i in range(n):
        ans.append(prefix)
        prefix*=nums[i]
    for i in range(n-1,-1,-1):
        ans[i]*=suffix
        suffix*=nums[i]
    return ans

if __name__=="__main__":
    nums=[1,2,3,4]
    print(Product_array_except_self(nums)) # Output: [24, 12, 8, 6]

    nums=[-1,1,0,-3,3]
    print(Product_array_except_self(nums)) # Output: [0, 0, 9, 0, 0]

