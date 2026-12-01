func rotate(nums []int, k int)  {
    n := len(nums)
	k %= n

    for k > 0 {
        i := n - 1
        for i > 0 {
            nums[i], nums[i - 1] = nums[i - 1], nums[i]
            i--
        }
        k--
    }
}
