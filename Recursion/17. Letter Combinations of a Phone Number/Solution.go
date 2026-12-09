func letterCombinations(digits string) []string {
    var res []string
    var add []rune
    solve(digits, add, 0, len(digits), &res)
    return res
}

func solve(digits string, add [] rune, i, n int, res* []string) {
    if i == n {
        *res = append(*res, string(add))
        return
    }

    get := getString(digits[i])
    for _, ch := range get {
        add = append(add, ch)
        solve(digits, add, i + 1, n, res)
        add = add[:len(add) - 1]
    }
}

func getString(digit byte) string {
    if digit == '2' {
        return "abc"
    } else if digit == '3' {
        return "def"
    } else if digit == '4' {
        return "ghi"
    } else if digit == '5' {
        return "jkl"
    } else if digit == '6' {
        return "mno"
    } else if digit == '7' {
        return "pqrs"
    } else if digit == '8' {
        return "tuv"
    } else {
        return "wxyz"
    }
}
