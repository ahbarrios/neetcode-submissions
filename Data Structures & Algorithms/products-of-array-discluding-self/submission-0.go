func productExceptSelf(nums []int) []int {
	left := make([]int, len(nums))
	for i, n := range nums {
		if i == 0 {
			left[i] = n
		} else {
			left[i] = left[i-1]*n
		}
	}

	right := make([]int, len(nums))
	for i := len(nums)-1; i >= 0; i-- {
		if i == len(nums)-1 {
			right[i] = nums[i]
		} else {
			right[i] = right[i+1]*nums[i]
		}
	}

	res := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		switch i {
		case 0:
			res[i] = right[i+1]
		case len(nums)-1:
			res[i] = left[i-1]
		default:
			res[i] = left[i-1] * right[i+1]
		}
	}
	
	return res
}
