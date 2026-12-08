func combinationSum(nums []int, target int) [][]int {
    var res [][]int
    var list []int
    n := len(nums)

    solve(0, &list, &res, target, n, nums)

    return res
}

func solve(sum int, list* []int, res* [][]int, t, n int, nums []int) {
    if sum >= t {
        if sum == t {
            temp := make([]int, len(*list))
            copy(temp, *list)
            *res = append(*res, temp)
        }
        return
    }

    for i := 0; i < n; i++ {
        if len(*list) == 0 || (*list)[len(*list) - 1] <= nums[i] {
            *list = append(*list, nums[i])
            solve(sum + nums[i], list, res, t, n, nums)
            *list = (*list)[: len(*list) - 1]
        }
    }
}
