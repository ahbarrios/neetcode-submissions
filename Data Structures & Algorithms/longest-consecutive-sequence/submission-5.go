func longestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		set[n] = struct{}{}
	}

	var res int 
	for _, n := range nums {
		// avoid counting at not starting subseq
		if _, ok := set[n - 1]; ok {
			continue
		}

		curr := n
		size := 1
		for {
			if _, ok := set[curr + 1]; !ok {
				break
			}
			curr++
			size++
		}

		res = max(size, res)
	}

	return res
}
