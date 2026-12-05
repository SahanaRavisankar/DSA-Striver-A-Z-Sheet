func smallestDivisor(nums []int, threshold int) int {
    high := 0
    low := 1
    for _, num := range nums {
        high = int(math.Max(float64(high), float64(num)))
    }

    for low <= high {
        mid := low + (high - low) / 2
        sum := getSum(nums, mid)

        if sum <= threshold {
            high = mid - 1
        } else {
            low = mid + 1
        }
    }

    return low
}

func getSum(nums []int, k int) int {
    sum := 0
    for _, num := range nums {
        sum += int(math.Ceil(float64(num) / float64(k)))
    }
    return sum
}
