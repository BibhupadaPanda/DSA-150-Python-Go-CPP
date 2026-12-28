def ContainerWithMost_Water(height: list[int]) -> int:
    left,right=0,len(height)-1
    max_area=0
    while left<right :
        width = right-left
        current_height = min(height[left], height[right])
        current_area= width*current_height
        max_area= max(max_area,current_area)

        # Move the pointer pointing to the shorter line inward, since moving the taller line inward cannot increase the area.
        if height[left]<height[right]:
            left+=1
        else:
            right-=1

    return max_area

if __name__=="__main__":
    height=[1,8,6,2,5,4,8,3,7]
    print(ContainerWithMost_Water(height))
    height=[1,1]
    print(ContainerWithMost_Water(height))
    height=[4,3,2,1,4]
    print(ContainerWithMost_Water(height))
    height=[1,2,1]
    print(ContainerWithMost_Water(height))