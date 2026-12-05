func minDays(bloomDay []int, m int, k int) int {
    low :=  1
    high := -1
    res := -1
    for _, num := range bloomDay {
        high = int(math.Max(float64(high), float64(num)))
    }

    for low <= high {
        mid := low + (high - low) / 2
        count := getCount(bloomDay, k, mid)

        if count >= m {
            res = mid
            high = mid - 1
        } else {
            low = mid + 1
        }
    }

    return res
}

func getCount(nums []int, k, day int) int {
    count := 0
    n := len(nums)

    for i := 0; i < n; i++ {
        k_ := 0

        for i < n && nums[i] <= day {
            k_++
            if k_ == k {
                break
            }
            i++
        }

        if k_ == k {
            count++
        }
    }

    return count
}
