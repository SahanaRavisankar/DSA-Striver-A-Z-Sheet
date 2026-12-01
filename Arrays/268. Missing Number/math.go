func missingNumber(nums []int) int {
    n := len(nums)
    sum := 0
    total := n * (n + 1) / 2

    for _, num := range nums {
        sum += num
    }

    return total - sum
}
