func subarraySum(nums []int, k int) int {
    res := 0
    n := len(nums)
    count := make(map[int]int)
    count[0]++

    for i := 1; i < n; i++ {
        nums[i] += nums[i - 1]
    }

    for _, num := range nums {
        if _, ok := count[num - k]; ok {
            res += count[num - k]
        }
        count[num]++
    }

    return res
}
