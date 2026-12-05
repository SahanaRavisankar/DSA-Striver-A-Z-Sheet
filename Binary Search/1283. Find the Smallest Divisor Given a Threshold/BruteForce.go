func smallestDivisor(nums []int, threshold int) int {
    high := 0
    res := 0
    for _, num := range nums {
        high = int(math.Max(float64(high), float64(num)))
    }

    for i := high; i >= 1; i-- {
        sum := 0
        for _, num := range nums {
            sum += int(math.Ceil(float64(num) / float64(i)))
        }
        if sum <= threshold {
            res = i;
        } else {
            break;
        }
    }

    return res;
}
