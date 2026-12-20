

func isPalindrome(s string) bool {
	bytes := []byte(s)
    newStr := make([]byte, 0)

    for i := range bytes {
        resChar := bytes[i]
        if resChar <= 'Z' && resChar >= 'A' {
            resChar += 32
        }

        if (resChar >= 'a' && resChar <= 'z') || (resChar >= '0' && resChar <= '9') {
            newStr = append(newStr, resChar)
        }
    }
    
    l, r := 0, len(newStr) - 1
    for l < r {
        if newStr[l] != newStr[r] {
            return false
        }
        l++
        r--
    }

    return true

}
