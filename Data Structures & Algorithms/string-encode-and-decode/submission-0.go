import (
	"fmt"
	"strconv"
	"strings"
)
type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	// 1. Сделать делиметр это len(runes) + diyas
	// 2. Добавить делиметр перед каждым словом
	// 3. Собрать это в единую строку

	res := ""
	for _, s := range strs {
		runes := []rune(s)
		lengthStr := strconv.Itoa(len(runes))
		delimeter := lengthStr + "#"
		res += delimeter + string(runes)
	}

	fmt.Println(res)

	return res
}

func (s *Solution) Decode(encoded string) []string {

	// 1. Нужно найти <число>#
	// 2. Потом сделать срез начиная после индекса где стоял делиметр до числа
	// 3. Этот срез добавить в результат
	// 5#?Hello5#?World
	res := make([]string, 0)
	for r := 0; r < len(encoded); {
		num := 0 
		for r < len(encoded) && encoded[r] >= '0' && encoded[r] <= '9' {
    		num = num*10 + int(encoded[r]-'0')
			r++
		}
		
		if encoded[r] == '#' {
			resStr := encoded[r+1:num+r+1]
			fmt.Println(resStr)
			res = append(res, resStr)
			r = r + num + 1
		}
	}
	
	return res
}
