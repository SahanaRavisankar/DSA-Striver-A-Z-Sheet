func spiralOrder(matrix [][]int) []int {
    m := len(matrix)
    n := len(matrix[0])
    dir := 0
    t := 0
    d := m - 1
    l := 0
    r := n - 1
    list := make([]int, m * n)
    k := 0

    for l <= r && t <= d {
        if dir == 0 {
            for i := l; i <= r; i++ {
                list[k] = matrix[t][i]
                k++
            }
            t++
        }

        if dir == 1 {
            for i := t; i <= d; i++ {
                list[k] = matrix[i][r]
                k++
            }
            r--
        }

        if dir == 2 {
            for i := r; i >= l; i-- {
                list[k] = matrix[d][i]
                k++
            }
            d--
        }

        if dir == 3 {
            for i := d; i >= t; i-- {
                list[k] = matrix[i][l]
                k++
            }
            l++
        }

        dir = (dir + 1) % 4
    }

    return list
}
