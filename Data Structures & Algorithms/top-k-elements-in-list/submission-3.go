func topKFrequent(nums []int, k int) []int {
	m := make(map[int]int)
	res := make([]int, 0)
	for _, num := range nums {
		m[num]++
	}

	for k > 0 {
		m1 := -100000000
		idx := 0
		for key, count := range m {
			if count > m1 {
				m1 = count
				idx= key
			}
		}
		res = append(res, idx)
		delete(m, idx)
		k--
	}
	
	return res
}
