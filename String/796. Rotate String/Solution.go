func rotateString(s string, goal string) bool {
    if len(s) != len(goal) {
        return false
    }

    for i := range len(s) {
        s = s[1:] + s[:1]
        if s == goal {
            return true
        }
        i++
    }

    return false
}
