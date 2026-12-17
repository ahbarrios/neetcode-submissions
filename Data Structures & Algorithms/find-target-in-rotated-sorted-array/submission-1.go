func search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo < hi {
		mid := lo + (hi - lo) / 2
		if nums[mid] > nums[hi] {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	cut := lo

	if res := bsearch(nums, 0, cut-1, target); res != -1 {
		return res
	} 

	return bsearch(nums, cut, len(nums)-1, target)
}

func bsearch(nums []int, lo, hi, target int) int {
	for lo <= hi {
		mid := lo + (hi - lo) / 2
		fmt.Println(lo, mid, hi)
		if nums[mid] == target {
			return mid
		}
		if target > nums[mid] {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return -1
}