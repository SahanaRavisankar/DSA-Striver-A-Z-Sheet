func setZeroes(matrix [][]int)  {
    row := make(map[int]struct{})
    col := make(map[int]struct{})
    m := len(matrix)
    n := len(matrix[0])

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if matrix[i][j] == 0 {
                row[i] = struct{}{}
                col[j] = struct{}{}
            }
        }
    }

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if _, ok := row[i]; ok {
                matrix[i][j] = 0
            }
            if _, ok := col[j]; ok {
                matrix[i][j] = 0
            }
        }
    }
}
