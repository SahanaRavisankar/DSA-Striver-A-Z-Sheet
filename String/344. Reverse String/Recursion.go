func reverseString(s []byte)  {
    i := 0
    j := len(s) - 1

    solve(s, i, j)
}

func solve(s []byte, i, j int) {
    if i >= j {
        return
    }
    s[i], s[j] = s[j], s[i]
    solve(s, i + 1, j - 1)
}
