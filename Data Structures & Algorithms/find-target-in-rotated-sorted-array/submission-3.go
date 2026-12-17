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

	lo, hi = 0, cut-1
	for lo <= hi {
		mid := lo + (hi - lo) / 2
		if nums[mid] == target {
			return mid
		}
		if target > nums[mid] {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	} 

	lo, hi = cut, len(nums)-1
	for lo <= hi {
		mid := lo + (hi - lo) / 2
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