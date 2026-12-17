import "sort"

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
	left, right :=  nums[:cut], nums[cut:]

	if cut > 0 && target >= nums[0] {
		pos := sort.Search(len(left), func (i int) bool {
			return left[i] >= target
		})
		if pos < len(left) && left[pos] == target {
			return pos
		}
	} else {
		pos := sort.Search(len(right), func (i int) bool {
			return right[i] >= target
		})
		if pos < len(right) && right[pos] == target {
			return pos + cut
		}
	}

	return -1
}