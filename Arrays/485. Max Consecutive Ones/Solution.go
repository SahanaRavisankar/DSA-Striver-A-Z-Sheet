func findMaxConsecutiveOnes(nums []int) int {
    sum := 0
    max := 0

    for _, num := range nums {
        if num == 0 {
            max = int(math.Max(float64(max), float64(sum)))
            sum = 0
        } else {
            sum += num
        }
    }
    max = int(math.Max(float64(max), float64(sum)))

    return max
}
