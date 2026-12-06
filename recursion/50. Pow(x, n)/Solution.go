func myPow(x float64, n int) float64 {
    if n < 0  {
        return 1 / power(x, -1 * int64(n))
    }
    return power(x, int64(n))
}

func power(x float64, n int64) float64 {
    if n == 0 {
        return 1
    }
    if n == 1 {
        return x
    }

    if n % 2 == 0 {
        return power(x * x, n / 2)
    }
    return power(x, n - 1) * x
}
