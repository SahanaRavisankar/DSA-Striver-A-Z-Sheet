func isPalindrome(s string) bool {
    i := 0
    j := len(s) - 1
    s = strings.ToLower(s)

    for i < j {
        for i < j && !isCharacter(s[i]) {
            i++
        }

        for i < j && !isCharacter(s[j]) {
            j--
        }

        if i < j && isCharacter(s[i]) && isCharacter(s[j]) {
            if s[i] != s[j] {
                return false
            }
            i++
            j--
        }
    }

    return true
}

func isCharacter(ch byte) bool {
    return (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')
}