func singleNonDuplicate(nums []int) int {
    n := len(nums)
    if n == 1 {
        return nums[0]
    }

    if nums[0] != nums[1] {
        return nums[0]
    } else if nums[n - 1] !=nums[n - 2] {
        return nums[n - 1]
    }

    i := 0
    for i < n {
        if i > 0 && i + 1 < n && nums[i - 1] != nums[i] && nums[i] != nums[i + 1] {
            return nums[i]
        }
        i++;
    }

    return nums[0]
}
