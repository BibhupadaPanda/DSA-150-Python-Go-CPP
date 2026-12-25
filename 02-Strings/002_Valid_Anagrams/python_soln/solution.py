def validAnagram(s: str, t:str)-> bool:
    if len(s)!=len(t):
        return False
    count = {} # dict/map to store the frequency of characters in string s
    for char in s:
        count[char]=count.get(char,0)+1 # increment the count of the character in the dictionary
    # now deduct char count from the dictionary for each character in string t
    for char in t:
        if char not in count:
            return False
        count[char]-=1
        if count[char]<0:
            return False
    for value in count.values():
        if value!=0:
            return False
    return True

if __name__ == "__main__":
    s = "anagram"
    t = "nagaram"
    print(validAnagram(s, t))  # Output: True

    s = "rat"
    t = "car"
    print(validAnagram(s, t))  # Output: False
    
