type IntOrInt64 interface {
    ~int | ~int64
}

func countGoodNumbers(n int64) int {
    a := (n + 1) / 2
    b := n / 2
    return getMod(findPower(5, a) * findPower(4, b))
}

func findPower(a int, b int64) int {
    if b == 0 {
        return 1
    }

    half := findPower(a, b / 2)
    res := getMod(half * half)

    if b % 2 == 1 {
        res = getMod(res * a)
    }

    return res
}

func getMod[T IntOrInt64](num T) int {
    const mod int64 = 1000000007
    return int(int64(num) % mod)
}
