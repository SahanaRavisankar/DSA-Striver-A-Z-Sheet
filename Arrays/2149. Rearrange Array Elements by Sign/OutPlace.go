func rearrangeArray(nums []int) []int {
    n := len(nums)
    res := make([]int, n)

    i := 0
    j := 0
    k := 0

    for k < n {
        for i < n && nums[i] < 0 {
            i++
        }
        res[k] = nums[i]
        i++
        k++
        
        for j < n && nums[j] > 0 {
            j++
        }
        res[k] = nums[j]
        j++
        k++
    }

    return res
}
