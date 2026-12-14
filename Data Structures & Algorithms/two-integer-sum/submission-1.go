func twoSum(nums []int, target int) []int {
	h := make(map[int]int, len(nums))
	for j, n := range nums {
		h[n] = j
	}

	for i, n := range nums {
		d := target - n
		if j, ok := h[d]; ok && i != j {
			return []int{i, j}
		}
	}

	return []int{}
}
