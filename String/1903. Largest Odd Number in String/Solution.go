func largestOddNumber(num string) string {
    i := lastOddIndex(num)
    if i == -1 {
        return ""
    }
    return num[0 : i + 1]
}

func lastOddIndex(num string) int {
    i := len(num) - 1
    for i >= 0 {
        if num[i] == '1' || num[i] == '3' || num[i] == '5' || num[i] == '7' || num[i] == '9' {
            return i
        }
        i--
    }
    return i
}