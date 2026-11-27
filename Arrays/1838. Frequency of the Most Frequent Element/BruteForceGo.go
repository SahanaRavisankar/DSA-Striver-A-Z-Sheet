import "math"

func maxFrequency(nums []int, k int) int {
    n := len(nums)
    slices.Sort(nums)
    count := 0

    for i := n - 1; i >= 0; i-- {
        numsFreq := 1
        num := nums[i]
        k_ := k
        for j := i - 1; j >= 0; j-- {
            if nums[j] == num {
                numsFreq++
            } else if num - nums[j] <= k_ {
                k_ -= (num - nums[j])
                numsFreq++
            }

            if num - nums[j] > k {
                break
            }
        }

        count = int(math.Max(float64(count), float64(numsFreq)))
    }

    return count
}