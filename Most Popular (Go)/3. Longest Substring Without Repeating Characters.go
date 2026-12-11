// 3. Longest Substring Without Repeating Characters
// Solved
// Medium
// Topics
// premium lock icon
// Companies
// Hint
// Given a string s, find the length of the longest substring without duplicate characters.

// Example 1:

// Input: s = "abcabcbb"
// Output: 3
// Explanation: The answer is "abc", with the length of 3. Note that "bca" and "cab" are also correct answers.
// Example 2:

// Input: s = "bbbbb"
// Output: 1
// Explanation: The answer is "b", with the length of 1.
// Example 3:

// Input: s = "pwwkew"
// Output: 3
// Explanation: The answer is "wke", with the length of 3.
// Notice that the answer must be a substring, "pwke" is a subsequence and not a substring.

// Constraints:

// 0 <= s.length <= 105
// s consists of English letters, digits, symbols and spaces.

// Sliding window. Set, two pointers, while s[r] is in set, remove it and l++,
// On every iteration add s[r] to set and update max length

package main

// O(n), O(m), n - length of string, total number of unique chars in the string
func lengthOfLongestSubstring(s string) int {
	charSet := make(map[byte]bool)
	l, res := 0, 0

	for r := 0; r < len(s); r++ {
		for charSet[s[r]] {
			delete(charSet, s[l])
			l++
		}
		charSet[s[r]] = true
		if r-l+1 > res {
			res = r - l + 1
		}
	}
	return res
}

// For Unicode chars
func lengthOfLongestSubstring2(s string) int {
	runes := []rune(s)
	charSet := make(map[rune]bool)
	l, res := 0, 0

	for r := 0; r < len(runes); r++ {
		for charSet[runes[r]] {
			delete(charSet, runes[l])
			l++
		}
		charSet[runes[r]] = true
		if r-l+1 > res {
			res = r - l + 1
		}
	}
	return res
}
