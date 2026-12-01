func removeDuplicates(nums []int) int {
    i := 0
    j := 0
    n := len(nums)

    for i < n && j < n {
        for j < n && nums[i] == nums[j] {
            j++
        }
        if i + 1 < n && j < n {
            i++
            nums[i] = nums[j]
        }
    }

    return i + 1
}
