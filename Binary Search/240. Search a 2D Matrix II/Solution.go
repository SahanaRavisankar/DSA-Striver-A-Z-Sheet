func searchMatrix(matrix [][]int, target int) bool {
    r := 0
    c := len(matrix[0]) - 1
    m := len(matrix)

    for r < m && c >= 0 {
        if matrix[r][c] == target {
            return true
        } else if matrix[r][c] < target {
            r++;
        } else {
            c--;
        }
    }

    return false
}
