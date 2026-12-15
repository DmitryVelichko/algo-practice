// 1832. Check if the Sentence Is Pangram
// Solved
// Easy
// Topics
// premium lock icon
// Companies
// Hint
// A pangram is a sentence where every letter of the English alphabet appears at least once.

// Given a string sentence containing only lowercase English letters, return true if sentence is a pangram, or false otherwise.

// Example 1:

// Input: sentence = "thequickbrownfoxjumpsoverthelazydog"
// Output: true
// Explanation: sentence contains at least one of every letter of the English alphabet.
// Example 2:

// Input: sentence = "leetcode"
// Output: false

// Constraints:

// 1 <= sentence.length <= 1000
// sentence consists of lowercase English letters.

package main

// O(n), O(1)
func checkIfPangram(sentence string) bool {
	var str string = "abcdefghijklmonpqrstuvwxyz"
	hm := make(map[byte]bool)
	for i := range str {
		hm[str[i]] = true
	}
	for _, char := range sentence {
		if _, ok := hm[byte(char)]; ok {
			delete(hm, byte(char))
		}
	}
	return len(hm) == 0
}
