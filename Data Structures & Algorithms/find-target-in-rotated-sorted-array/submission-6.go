import "sort"

func search(nums []int, target int) int {
	cut := sort.Search(len(nums), func (i int) bool {
		return nums[i] <= nums[len(nums)-1]
	})
	fmt.Println(cut)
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