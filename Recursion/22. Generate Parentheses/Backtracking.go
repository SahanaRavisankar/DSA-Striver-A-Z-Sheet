func generateParenthesis(n int) []string {
    var res []string
    if n == 1 {
        res = append(res, "()")
        return res
    }

    solve("", 2 * n, &res)

    return res
}

func solve(s string, n int, res* []string) {
    if len(s) == n {
        if check(s) {
            *res = append(*res, s)
        }
        return
    }

    solve(s + "(", n, res)
    solve(s + ")", n, res)
}

func check(s string) bool {
    var stack []byte
    for i := range len(s) {
        if s[i] == ')' {
            if len(stack) == 0 {
                return false
            }
            stack = stack[:len(stack) - 1]
        } else {
            stack = append(stack, '(')
        }
    }
    return len(stack) == 0
}
