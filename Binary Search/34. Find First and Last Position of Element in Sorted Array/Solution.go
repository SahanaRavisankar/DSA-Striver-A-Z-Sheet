func searchRange(nums []int, target int) []int {
    n := len(nums)
    if n == 0 {
        return []int{-1, -1}
    } else if n == 1 {
        if nums[0] == target {
            return []int{0, 0}
        }
        return []int{-1, -1}
    }

    lower := binarySearch(nums, target, true)
    upper := binarySearch(nums, target, false)

    return []int{lower, upper}
}

func binarySearch(nums []int, t int, low bool) int {
    res := -1
    l := 0
    h := len(nums) - 1

    for l <= h {
        m := l + (h - l) / 2
        if low {
            if nums[m] >= t {
                res = m
                h = m - 1
            } else {
                l = m + 1
            }
        } else {
            if nums[m] <= t {
                res = m
                l = m + 1
            } else {
                h = m - 1
            }
        }
    }

    if res == -1 || nums[res] != t {
        return -1
    }
    return res
}
