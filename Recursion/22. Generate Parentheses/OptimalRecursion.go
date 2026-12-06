func generateParenthesis(n int) []string {
    var res []string
    if n == 1 {
        res = append(res, "()")
        return res
    }

    solve("", n, 0, 0, &res)

    return res
}

func solve(s string, n, open, close int, res* []string) {
    if close == n && open == n {
        *res = append(*res, s)
        return
    }

    if open < n {
        solve(s + "(", n, open + 1, close, res)
    }

    if open > close && close < n {
        solve(s + ")", n, open, close + 1, res)
    }
}
