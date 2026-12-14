import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	res := make([][]int, 0)
	for i := 0; i < len(nums)-2; i++ {
		if i > 0 && nums[i-1] == nums[i] {
			continue
		}
		// two-pointers
		for j, k := i+1, len(nums)-1; j < k; {
			sum := nums[i] + nums[j] + nums[k]
			switch {
			case sum > 0:
				k--
			case sum < 0:
				j++
			default:
				res = append(res, []int{nums[i], nums[j], nums[k]})
				for j = j+1; j < k && nums[j-1] == nums[j]; j++ {} 
				for k = k-1; j < k && nums[k+1] == nums[k]; k-- {} 
			}
		}
	}
	return res
}
