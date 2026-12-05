func minEatingSpeed(piles []int, h int) int {
    low := 1
    high := 1
    res := -1
    for _, nums := range piles {
        high = int(math.Max(float64(high), float64(nums)))
    }

    for low <= high {
        mid := low + (high - low) / 2
        sum := solve(piles, mid, h)
        if sum > h {
            low = mid + 1
        } else {
            res = mid
            high = mid - 1
        }
    }

    return res
}

func solve(piles []int, time, hour int) int {
    sum := 0
    for _, nums := range piles {
        sum += int(math.Ceil(float64(nums) / float64(time)))
    }
    return sum
}
