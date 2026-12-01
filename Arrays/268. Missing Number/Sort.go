func missingNumber(nums []int) int {
    slices.Sort(nums)
    n := len(nums)

    for i := 0; i < n; i++ {
        if nums[i] != i {
            return i
        }
    }

    return nums[n - 1] + 1
}
