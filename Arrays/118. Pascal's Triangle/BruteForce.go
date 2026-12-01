func generate(numRows int) [][]int {
    var res [][]int

    for i := 1; i <= numRows; i++ {
        row := make([]int, i);
        row[0] = 1
        row[i - 1] = 1

        for j := 1; j < i - 1; j++ {
            sum := res[i - 2][j - 1] + res[i - 2][j]
            row[j] = sum
        }

        res = append(res, row)
    }

    return res
}
