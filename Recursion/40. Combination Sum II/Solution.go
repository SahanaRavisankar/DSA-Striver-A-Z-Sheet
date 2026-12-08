func combinationSum2(nums []int, target int) [][]int {
    var res [][]int
    var list []int
    n := len(nums)
    slices.Sort(nums)

    solve(0, 0, nums, &list, &res, n, target)

    return res
}

func solve(i, sum int, nums []int, list* []int, res* [][]int, n, target int) {
    if sum >= target {
        if sum == target {
            temp := make([]int, len(*list))
            copy(temp, *list)
            *res = append(*res, temp)
        }
        return
    }

    for idx := i; idx < n; idx++ {
        if idx > i && nums[idx - 1] == nums[idx] {
            continue
        }

        if nums[idx] + sum > target {
            break
        }

        *list = append(*list, nums[idx])
        solve(idx + 1, sum + nums[idx], nums, list, res, n, target)
        *list = (*list)[: len(*list) - 1]
    }
}
