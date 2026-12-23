type DynamicArray struct {
	baseArray *[]int
}

func NewDynamicArray(capacity int) *DynamicArray {
	baseArray := make([]int, 0, capacity)
	return &DynamicArray{
		baseArray: &baseArray,
	}
}

func (da *DynamicArray) Get(i int) int {
	return (*da.baseArray)[i]
}

func (da *DynamicArray) Set(i int, n int) {
	arr := *da.baseArray
	arr[i] = n
}

func (da *DynamicArray) Pushback(n int) {
	*da.baseArray = append(*da.baseArray, n)
}

func (da *DynamicArray) Popback() int {
	el := (*da.baseArray)[len(*da.baseArray)-1]
	newArr := (*da.baseArray)[:len(*da.baseArray)-1]
	da.baseArray = &newArr
	return el
}

func (da *DynamicArray) resize() {
	newArr := make([]int, 0, cap(*da.baseArray) * 2)
	copy(newArr, *da.baseArray)
	da.baseArray = &newArr
}

func (da *DynamicArray) GetSize() int {
	return len(*da.baseArray)
}

func (da *DynamicArray) GetCapacity() int {
	return cap(*da.baseArray)
}

