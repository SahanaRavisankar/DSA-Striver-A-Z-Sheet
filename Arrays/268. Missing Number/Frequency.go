func missingNumber(nums []int) int {
    n := len(nums)
    set := make([]int, n + 1)

    for i := 0; i < n; i++ {
        set[nums[i]]++
    }

    for i := 0; i <= n; i++ {
        if set[i] == 0 {
            return i;
        }
    }

    return n + 1
}
