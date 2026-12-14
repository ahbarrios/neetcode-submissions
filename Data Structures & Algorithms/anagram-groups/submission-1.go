func groupAnagrams(strs []string) [][]string {
	set := make(map[[26]int]int, len(strs))
	res := make([][]string, 0, len(strs))

	for _, w := range strs {
		var k [26]int
		for _, c := range w {
			k[c - 'a']++
		}

		if i, ok := set[k]; ok {
			res[i] = append(res[i], w)
		} else {
			set[k] = len(res)
			res = append(res, []string{w})
		}
	}

	return res
}