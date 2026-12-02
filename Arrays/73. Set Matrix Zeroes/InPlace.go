func setZeroes(matrix [][]int)  {
    m := len(matrix)
    n := len(matrix[0])
    row := false
    col := false

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if matrix[i][j] == 0 {
                if i == 0 {
                    row = true
                }
                if j == 0 {
                    col = true
                }

                matrix[0][j] = 0
                matrix[i][0] = 0
            }
        }
    }

    for i := 1; i < m; i++ {
        for j := 1; j < n; j++ {
            if matrix[i][j] == 0 {
                continue
            }

            if matrix[i][0] == 0 || matrix[0][j] == 0 {
                matrix[i][j] = 0
            }
        }
    }

    if row {
        for j := 0; j < n; j++ {
            matrix[0][j] = 0
        }
    }

    if col {
        for i := 0; i < m; i++ {
            matrix[i][0] = 0
        }
    }
}
