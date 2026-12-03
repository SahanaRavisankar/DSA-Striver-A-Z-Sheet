func search(nums []int, target int) int {
    l := 0
    n := len(nums)
    h := n - 1

    for l <= h {
        mid := l + (h - l) / 2
        if nums[mid] == target {
            return mid
        } else if nums[mid] > target {
            h = mid - 1
        } else {
            l = mid + 1
        }
    }

    return -1
}
