func topKFrequent(nums []int, k int) []int {
	set := make(map[int]int, len(nums))
	for _, n := range nums {
		set[n]++
	}

	res := make([]int, 0, k)
	for ; k > 0; k-- {
		var maxc, maxn int
		for n, c := range set {
			if c == max(maxc, c) {
				maxc, maxn = c, n
			}
		}
		res = append(res, maxn)
		delete(set, maxn)
	}

	return res
}
