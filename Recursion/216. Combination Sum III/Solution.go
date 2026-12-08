func combinationSum3(k int, n int) [][]int {
    var res [][]int
    var list []int
    solve(1, 0, k, n, &res, &list, 0);
    return res
}

func solve(idx, sum, k, n int, res* [][]int, list* []int, l int) {
    if l == k {
        if sum == n {
            temp := make([]int, len(*list))
            copy(temp, *list)
            *res = append(*res, temp)
        }
        return
    }

    for i := idx; i <= 9; i++ {
        *list = append(*list, i)
        solve(i + 1, sum + i, k, n, res, list, l + 1)
        *list = (*list)[: len(*list) - 1]
    }
}
