func shipWithinDays(weights []int, days int) int {
    low := 0; high := 0;
    for _, num := range weights {
        low = int(math.Max(float64(low), float64(num)))
        high += num
    }
    res := high

    for low <= high {
        mid := low + (high - low) / 2
        sum := solve(weights, mid);
        if sum <= days {
            res = mid
            high = mid - 1
        } else {
            low = mid + 1
        }
    }

    return res
}

func solve(nums []int, cap int) int {
    day := 1
    sum := 0
    for _, num := range nums {
        if (num + sum > cap) {
            day++
            sum = num
        } else {
            sum += num
        }
    }
    return day
}
