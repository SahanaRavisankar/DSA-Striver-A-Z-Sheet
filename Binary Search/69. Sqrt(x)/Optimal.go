func mySqrt(x int) int {
    l := 0; h := (x / 2) + 1

    for l <= h {
        n := l + (h - l) / 2
        if n * n == x {
            return n
        } else if n * n < x {
            l = n + 1
        } else {
            h = n - 1
        }
    }

    return l - 1
}
