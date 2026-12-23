func twoSum(numbers []int, target int) []int { // 1,2,5,8,9 k = 7
	l, r := 0, len(numbers) - 1 

	for l < r {

		if numbers[r] + numbers[l] == target {
			break
		} else if numbers[r] + numbers[l] < target {
			l++
		} else if numbers[r] + numbers[l] > target {
			r--
		}
		
	}
	

	return []int{l+1, r+1}
}
