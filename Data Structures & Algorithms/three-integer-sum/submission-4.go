import (
	"slices"
)

func threeSum(nums []int) [][]int {
	res := [][]int{}

	slices.Sort(nums)
	for i := 0; i < len(nums); i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		j, k := i+1, len(nums) - 1
		target := -(nums[i])
		for j < k {
			if target == nums[j] + nums[k] {
				res = append(res, []int{nums[i], nums[j], nums[k]})
				j++
				k--
				for j < k && nums[j] == nums[j-1] {
					j++
				}
				for j < k && nums[k] == nums[k+1] {
					k--
				}
			} else if target < nums[j] + nums[k] {
				k--
			} else {
				j++
			}
		}
	}

	return res
}