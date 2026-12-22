import (
	"fmt"
	"container/heap"
)

func longestConsecutive(nums []int) int {

	if len(nums) == 0 {
		return 0
	}

	m := make(map[int]struct{})
	h := (*IntHeap)(&nums)
	heap.Init(h)
	res := 0

	for _, val := range nums {
		m[val] = struct{}{}
	}

	for h.Len() > 0 {
		count := 1
		el := heap.Pop(h).(int)

		for i := range m {			
			_ = i
			if _, ok := m[el+count]; ok {
				count++
				if h.Len() > 0 {
					heap.Pop(h)
				}
			} else {
				res = max(count, res)
				break
			}
		}
	}

	return res
}

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}





