import "math"

func maxFrequency(nums []int, k int) int {
    n := len(nums)
    slices.Sort(nums)
    count := 0
    prefix := make([]int, n)
    prefix[0] = nums[0]

    for i := 1; i < n; i++ {
        prefix[i] = prefix[i - 1] + nums[i]
    }

    i := 0
    j := 0
    for i < n {
        total := i - j + 1
        total *= nums[i]
        sum := prefix[i]
        if j > 0 {
            sum -= prefix[j - 1]
        }

        if total - sum <= k {
            count = int(math.Max(float64(i - j + 1), float64(count)))
            i++
        } else {
            j++
        }
    }

    return count
}