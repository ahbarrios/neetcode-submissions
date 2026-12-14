func topKFrequent(nums []int, k int) []int {
	set := make(map[int]int, len(nums)+1)
	for _, n := range nums {
		set[n]++
	}

	bucket := make([][]int, len(nums)+1)
	for n, c := range set {
		bucket[c] = append(bucket[c], n)
	}

	res := make([]int, 0, k)
	for i := len(bucket)-1; len(res) != k && i >= 0; i-- {
		res = append(res, bucket[i]...)
	}

	return res
}
