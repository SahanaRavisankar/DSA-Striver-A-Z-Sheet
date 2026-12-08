func searchMatrix(matrix [][]int, target int) bool {
    m := len(matrix)
    n := len(matrix[0])
    low := 0
    high := m * n - 1

    for low <= high {
        mid := low + (high - low) / 2
        if matrix[mid / n][mid % n] > target {
            high = mid - 1
        } else if matrix[mid / n][mid % n] < target {
            low = mid + 1
        } else {
            return true
        }
    }

    return false
}
