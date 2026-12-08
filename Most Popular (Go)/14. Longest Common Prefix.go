// 14. Longest Common Prefix
// Solved
// Easy
// Topics
// premium lock icon
// Companies
// Write a function to find the longest common prefix string amongst an array of strings.

// If there is no common prefix, return an empty string "".

// Example 1:

// Input: strs = ["flower","flow","flight"]
// Output: "fl"
// Example 2:

// Input: strs = ["dog","racecar","car"]
// Output: ""
// Explanation: There is no common prefix among the input strings.

// Constraints:

// 1 <= strs.length <= 200
// 0 <= strs[i].length <= 200
// strs[i] consists of only lowercase English letters if it is non-empty.

package main

// Character 0: Check string 1, check string 2... etc
// O(n*m), n=number of strings, m=length of the shortest string, Space: O(1)
// 100% unicode safe
func longestCommonPrefix(strs []string) string {
	runeFirstWord := []rune(strs[0])
	res := []rune{}

	for i := 0; i < len(runeFirstWord); i++ {
		for _, str := range strs {
			runeStr := []rune(str)
			if i == len(runeStr) || runeStr[i] != runeFirstWord[i] {
				return string(res)
			}
		}
		res = append(res, runeFirstWord[i])
	}
	return string(res)
}

// 100%  safe for ascii chars
func longestCommonPrefix2(strs []string) string {
	for i := 0; i < len(strs[0]); i++ {
		for _, s := range strs {
			if i == len(s) || s[i] != strs[0][i] {
				return s[:i]
			}
		}
	}
	return strs[0]
}
