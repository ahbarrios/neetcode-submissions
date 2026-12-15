func lengthOfLongestSubstring(s string) int {
	var res int

	set := make(map[byte]struct{}, len(s))
	for l, r := 0, 0; r < len(s); r++ {
		for {
			if _, ok := set[s[r]]; !ok {
				break
			} 
			delete(set, s[l])
			l++
		}
		set[s[r]] = struct{}{}
		res = max(res, r - l + 1)
	}

	return res
}
