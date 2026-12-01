func maxSubArray(nums []int) int {
    sum := 0
    max := nums[0]
    
    for _, n := range nums {
        sum += n
        max = int(math.Max(float64(max), float64(sum)))
        sum = int(math.Max(float64(0), float64(sum)))
    }

    return max
}
