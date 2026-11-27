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

    for i := 0; i < n; i++ {
        count = int(math.Max(float64(count), binarySearchIndex(i, nums, k, prefix)))
    }

    return count
}

func binarySearchIndex(idx int, nums []int, k int, prefix []int) float64 {
    l := 0
    r := idx
    res := idx

    for l <= r {
        mid := l + (r - l) / 2;
        prod := nums[idx] * (idx - mid + 1)
        sum := prefix[idx] - prefix[mid] + nums[mid];

        if prod - sum <= k {
            r = mid - 1
            res = mid
        } else {
            l = mid + 1
        }
    }

    return float64(idx - res + 1)
}