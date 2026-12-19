import (
	"slices"
)
	


func groupAnagrams(strs []string) [][]string {
	res := make([][]string, 0)
	m := make(map[string][]string)

	for _, s := range strs {
		s2 := []rune(s)
		
		slices.Sort(s2)
		if val, ok := m[string(s2)]; ok {
			val = append(val, s)
			m[string(s2)] = val
		} else {
			sl := make([]string, 0)
			sl = append(sl, s)
			m[string(s2)] = sl
		}
	}

	for _, val := range m {
		res = append(res, val)
	}

	return res

}


// act pots tops cat stop hat
// 1. шаг: сортировка слова по алфавиту
// 2. шаг: поместим слово в map, и массив слов в map[string][]string, где ключ - это отсортированное слово, а значение - это массив слов, которые мы нашли.  

