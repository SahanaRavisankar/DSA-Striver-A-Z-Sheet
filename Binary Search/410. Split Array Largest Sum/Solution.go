func splitArray(nums []int, k int) int {
    l := 0; r := 0;
    for _, n := range nums {
        r += n
        l = int(math.Max(float64(l), float64(n)))
    }

    for l <= r {
        mid := l + (r - l) / 2
        if check(nums, mid, k) {
            l = mid + 1
        } else {
            r = mid - 1
        }
    }
    
    return l
}

func check(nums []int, mid, k int) bool {
    split := 1
    sum := 0
    
    for _, n := range nums {
        if sum + n > mid {
            sum = n
            split++
        } else {
            sum += n
        }
    }

    return split > k
}