func findKthPositive(arr []int, k int) int {
    low := 0
    high := len(arr) - 1

    for low <= high {
        mid := low + (high - low) / 2
        missing := arr[mid] - mid - 1
        if missing >= k {
            high = mid - 1
        } else {
            low = mid + 1
        }
    }

    return low + k
}
