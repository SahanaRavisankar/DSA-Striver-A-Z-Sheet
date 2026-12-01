func rotate(nums []int, k int)  {
    n := len(nums)
    if n == 1 || k == 0 {
        return
    }

    k %= n

    first := nums[:n - k]
    second := nums[n - k:]
    merged := append(second, first...)

    copy(nums, merged)
}
