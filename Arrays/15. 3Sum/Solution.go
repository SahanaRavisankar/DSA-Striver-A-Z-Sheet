func threeSum(nums []int) [][]int {
    slices.Sort(nums)
    n := len(nums)
    i := 0
    var res [][]int

    for i < n {
        if i == 0 || (i > 0 && nums[i - 1] != nums[i]) {
            twoSum(i + 1, n - 1, -nums[i], nums, &res)
        }
        i++
    }

    return res
}

func twoSum(i, j, t int, nums []int, res *[][]int) {
    for i < j {
        if nums[i] + nums[j] > t {
            j--
        } else if nums[i] + nums[j] < t {
            i++
        } else {
            for i + 1 < j && nums[i + 1] == nums[i] {
                i++
            }
            for j - 1 > i && nums[j - 1] == nums[j] {
                j--
            }
            if  (i + 1 < j && nums[i + 1] != nums[i] && j - 1 > i && nums[j - 1] != nums[j]) || i + 1 == j {
                var list []int
                list = append(list, -t, nums[i], nums[j])
                *res = append(*res, list)
                i++
                j--
            }
        }
    }
}
