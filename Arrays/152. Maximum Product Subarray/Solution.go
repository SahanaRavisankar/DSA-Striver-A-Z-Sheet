func maxProduct(nums []int) int {
    front := 1; back := 1; max := nums[0];
    n := len(nums)

    for i := range n {
        front *= nums[i]
        back *= nums[n - 1 - i]
        max = int(math.Max(float64(max),
                  math.Max(float64(front), float64(back))))
        if front == 0 {
            front = 1
        }
        if back == 0 {
            back = 1
        }
    }

    return max
}
