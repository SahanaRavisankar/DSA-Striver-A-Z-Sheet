func isAnagram(s string, t string) bool {
    if len(s) != len(t) {
        return false
    }

    freq := make([]int, 26)
    for i := range len(s) {
        freq[s[i] - 'a']++
        freq[t[i] - 'a']--
    }

    for _, i := range freq {
        if i != 0 {
            return false
        }
    }

    return true
}
