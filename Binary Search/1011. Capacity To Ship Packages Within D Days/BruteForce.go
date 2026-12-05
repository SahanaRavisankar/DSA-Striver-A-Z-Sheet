func shipWithinDays(weights []int, days int) int {
    low := 0; high := 0;
    for _, num := range weights {
        low = int(math.Max(float64(low), float64(num)))
        high += num
    }
    res := high

    for i := high; i >= low; i-- {
        sum := solve(weights, i);
        if sum <= days {
            res = i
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
