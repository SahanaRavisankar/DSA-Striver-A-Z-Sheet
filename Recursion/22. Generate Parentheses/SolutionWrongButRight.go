func generateParenthesis(n int) []string {
    var res []string
    if n == 1 {
        res = append(res, "()")
        return res
    }

    temp := generateParenthesis(n - 1)
    
    remove := strings.Repeat("()", n)
    for _, str := range temp {
        s1 := "(" + str + ")"
        s2 := "()" + str
        s3 := str + "()"
        if s3 == remove {
            res = append(res, s1, s2)
        } else {
            res = append(res, s1, s2, s3)
        }
    }

    return res
}
