func mySqrt(x int) int {
    n := 0

    for n := range (x / 2) + 2 {
        if n * n == x {
            return n
        }

        if n * n > x {
            return n - 1
        }
    }

    return n
}
