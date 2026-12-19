

func topKFrequent(nums []int, k int) []int {
	m := make(map[int]int)
	res := make([]int, 0)
	freq := make([][]int, len(nums)+1) 
	for _, num := range nums {
		m[num]++ 
	}

	for k, v := range m {
		arr := freq[v]
		arr = append(arr, k)
		freq[v] = arr
	}
	
	for i := len(freq) - 1; i > 0; i-- {
		if len(freq[i]) > 0 {
			res = append(res, freq[i]...)
		}
		if len(res) == k {
			return res
		}
	}

	return res
}
