func subsetsWithDup(nums []int) [][]int {
    n := len(nums)
    var res [][]int
    var list []int
    slices.Sort(nums)

    solve(0, n, nums, &res, &list)

    return res
}

func solve(i, n int, nums []int, res* [][]int, list* []int) {
    temp := make([]int, len(*list))
    copy(temp, *list)
    *res = append(*res, temp)

    for idx := i; idx < n; idx++ {
        if idx > i && nums[idx - 1] == nums[idx] {
            continue
        }

        *list = append(*list, nums[idx])
        solve(idx + 1, n, nums, res, list)
        *list = (*list)[: len(*list) - 1]
    }
}
