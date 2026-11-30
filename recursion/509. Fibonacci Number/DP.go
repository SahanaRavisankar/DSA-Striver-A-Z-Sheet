func fib(n int) int {
    if n == 0 || n == 1 {
        return n
    }
    dp := make([]int, n + 1)
    for i := range dp {
        dp[i] = -1
    }
    dp[0] = 0
    dp[1] = 1

    return solve(n, dp)
}

func solve(n int, dp []int) int {
    if dp[n] != -1 {
        return dp[n]
    }
    dp[n] = solve(n - 1, dp) + solve(n - 2, dp)
    return dp[n]
}
