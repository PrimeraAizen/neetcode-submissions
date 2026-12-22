func productExceptSelf(nums []int) []int {
	res := make([]int, len(nums))

	left := 1
	for i, v := range nums {
		res[i] = left
		left *= v
	}

	right := 1
	for i := len(nums) - 1; i >= 0; i-- {
		res[i] *= right
		right *= nums[i]
	}
	return res
}
