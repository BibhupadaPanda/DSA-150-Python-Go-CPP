package main

import "fmt"

func valid_anagrams(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	// create a hashmap to store the frequency of characters in string s
	freq_count := make(map[rune]int)

	for _, char := range s {
		freq_count[char]++
	}
	// iterate through string t and decrement the frequency of characters in the hashmap//
	for _, char := range t {
		if _, exists := freq_count[char]; !exists {
			return false
		}
		freq_count[char]--
		if freq_count[char] == 0 {
			delete(freq_count, char)
		}
	}
	return len(freq_count) == 0
}

func main() {
	s := "anagram"
	t := "nagaram"
	fmt.Println(valid_anagrams(s, t)) // Output: true

	s = "rat"
	t = "car"
	fmt.Println(valid_anagrams(s, t)) // Output: false

}
