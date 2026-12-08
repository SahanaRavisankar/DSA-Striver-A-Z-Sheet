func findPeakElement(nums []int) int {
    l := 0
    r := len(nums) - 1

    for l <= r {
        m := l + (r - l) / 2
        a := math.MinInt
        if m - 1 >= 0 {
            a = nums[m - 1]
        }
        b := math.MinInt
        if m + 1 <= len(nums) - 1 {
            b = nums[m + 1]
        }

        if a < nums[m] && nums[m] > b {
            return m;
        } else if a < nums[m] && nums[m] < b {
            l = m + 1
        } else {
            r = m - 1
        }
    }

    return len(nums) - 1
}
