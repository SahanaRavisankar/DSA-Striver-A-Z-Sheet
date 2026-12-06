func subsets(nums []int) [][]int {
    var res [][]int
    var list []int

    solve(0, len(nums), &res, &list, nums)

    return res
}

func solve(i, n int, res *[][]int, list *[]int, nums []int) {
    if i == n {
        temp := make([]int, len(*list))
        copy(temp, *list)
        *res = append(*res, temp)
        return
    }

    solve(i + 1, n, res, list, nums)
    *list = append(*list, nums[i])
    solve(i + 1, n, res, list, nums)
    *list = (*list)[:len(*list) - 1]
}
