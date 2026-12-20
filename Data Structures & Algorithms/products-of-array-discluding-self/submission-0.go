func productExceptSelf(nums []int) []int {
	allNums := 1
	nums2 := make([]int, len(nums))
	exceptionIndex := -1
	exceptionCount := 0

	for i := range nums {
		if nums[i] == 0 {
			allNums *= 1
			exceptionIndex = i
			exceptionCount++
		} else {
			allNums *= nums[i]
		}
	}

	if exceptionCount > 1 {
		return nums2
	}

	if exceptionIndex != -1 {
		for i := range nums {
			if i == exceptionIndex {
				nums2[i] = allNums
			} else {
				nums2[i] = 0
			}
		}

		return nums2
	}

	for i := range nums {
		nums2[i] = int(allNums / nums[i])
	}

	return nums2
}
