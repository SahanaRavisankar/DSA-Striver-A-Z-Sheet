func singleNonDuplicate(nums []int) int {
    n := len(nums)
    if n == 1 {
        return nums[0]
    } else if nums[0] != nums[1] {
        return nums[0]
    } else if nums[n - 1] != nums[n - 2] {
        return nums[n - 1]
    }

    i := 0
    j := n - 1
    for i <= j {
        m := i + (j - i) / 2
        if m > 0 && m + 1 < n && nums[m - 1] != nums[m] && nums[m] != nums[m + 1] {
            return nums[m]
        } else if (m % 2 == 1 && m > 0 && nums[m - 1] == nums[m]) || (m % 2 == 0 && m + 1 < n && nums[m + 1] == nums[m]) {
            i = m + 1
        } else {
            j = m - 1
        }
    }
    return - 1
}
