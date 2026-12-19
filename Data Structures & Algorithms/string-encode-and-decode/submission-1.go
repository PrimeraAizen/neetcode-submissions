import (
	"fmt"
	"strconv"
	"strings"
)
type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	res := ""
	for _, s := range strs {
		delimeter := strconv.Itoa(len(s)) + "#"
		res += delimeter + s
	}

	return res
}

func (s *Solution) Decode(encoded string) []string {
	res := make([]string, 0)
	for r := 0; r < len(encoded); {
		num := 0 
		for r < len(encoded) && encoded[r] >= '0' && encoded[r] <= '9' {
    		num = num*10 + int(encoded[r]-'0')
			r++
		}
		
		if encoded[r] == '#' {
			resStr := encoded[r+1:num+r+1]
			res = append(res, resStr)
			r = r + num + 1
		}
	}
	
	return res
}
