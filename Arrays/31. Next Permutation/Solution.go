func nextPermutation(nums []int)  {
    n := len(nums)
    idx := -1
    if n == 1 {
        return
    }

    for i := n - 1; i > 0; i-- {
        if nums[i - 1] < nums[i] {
            idx = i - 1
            break
        }
    }

    if idx != -1 {
        idx_ := idx + 1
        for i := idx + 1; i < n; i++ {
            if nums[i] > nums[idx] && nums[i] <= nums[idx_] {
                idx_ = i
            }
        }
        nums[idx], nums[idx_] = nums[idx_], nums[idx]
    }

    idx++
    n--
    for idx < n {
        nums[idx], nums[n] = nums[n], nums[idx]
        idx++
        n--
    }
}
