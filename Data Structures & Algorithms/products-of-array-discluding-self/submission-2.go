import "fmt"

func productExceptSelf(nums []int) []int {
	prefix := buildPrefix(nums)
	suffix := buildSuffix(nums)

	res := make([]int, len(nums))

	for i := range nums {
		if i == 0 {
			res[i] = suffix[i+1]
		} else if i == len(nums) - 1 {
			res[i] = prefix[i-1]
		} else {
			res[i] = prefix[i-1] * suffix[i+1]
		}

	}
	
	return res
}


func buildPrefix(a []int) []int {
	n := len(a)
	p := make([]int, n)
	p[0] = a[0]
	for i := 0; i < n-1; i++ {
		p[i+1] = p[i] * a[i+1]
	}

	return p
}

func buildSuffix(a []int) []int {
	n := len(a)
	s := make([]int, n)
	s[n-1] = a[n-1]
	for i := n-1; i >= 1; i-- {
		s[i-1] = s[i] * a[i-1]
	}

	return s
}
