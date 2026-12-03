func search(nums []int, target int) int {
    l := findMin(nums)
    idx := binarySearch(nums, 0, l - 1, target)
    if idx != -1 {
        return idx
    }
    return binarySearch(nums, l, len(nums) - 1, target);
}

func findMin(nums []int) int {
    l := 0
    h := len(nums) - 1
    
    for l < h {
        m := l + (h - l) / 2
        if nums[m] > nums[h] {
            l = m + 1
        } else {
            h = m
        }
    }

    return l
}

func binarySearch(nums []int, l, h, t int) int {
    for l <= h {
        m := l + (h - l) / 2
        if nums[m] == t {
            return m
        } else if nums[m] < t {
            l = m + 1
        } else {
            h = m - 1
        }
    }
    return -1
}
