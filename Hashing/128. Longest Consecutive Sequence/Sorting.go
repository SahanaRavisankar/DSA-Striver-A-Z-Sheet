func longestConsecutive(nums []int) int {
    slices.Sort(nums)
    n := len(nums)
    l := 1
    max := 1

    for i := 1; i < n; i++ {
        if nums[i - 1] + 1 == nums[i] {
            l++
        } else if (nums[i - 1] == nums[i]) {
            continue
        } else {
            l = 1
        }
        max = int(math.Max(float64(max), float64(l)))
    }

    return max
}
