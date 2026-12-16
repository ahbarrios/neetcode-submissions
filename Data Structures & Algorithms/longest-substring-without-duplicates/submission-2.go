func lengthOfLongestSubstring(s string) int {
	var (
		res int
		lastIdx [256]int
	)

	for l, r := 0, 0; r < len(s); r++ {
		if i := lastIdx[s[r]]; i > l {
			// here's the catch its now shifted below 
			// so it not need i + 1 here!
			l = i 
		} 
		lastIdx[s[r]] = r + 1 // shif by 1
		res = max(res, r - l + 1)
	}

	return res
}
