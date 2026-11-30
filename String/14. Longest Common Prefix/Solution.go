func longestCommonPrefix(strs []string) string {
    if len(strs) == 1 {
        return strs[0]
    }

    slices.Sort(strs)
    str := ""

    i := 0

    for i < len(strs[0]) && i < len(strs[len(strs) - 1]) {
        if strs[0][i] == strs[len(strs) - 1][i] {
            str += string(strs[0][i])
            i++
        } else {
            break
        }
    }

    return str
}
