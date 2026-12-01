func missingNumber(nums []int) int {
    n := len(nums)
    set := make(map[int]struct{})

    for i := 0; i < n; i++ {
        set[nums[i]] = struct{}{}
    }

    for i := 0; i <= n; i++ {
        if _, ok := set[i]; !ok {
            return i;
        }
    }

    return n + 1
}
