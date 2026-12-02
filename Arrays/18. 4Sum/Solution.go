func fourSum(nums []int, target int) [][]int {
    n := len(nums)
    slices.Sort(nums)
    var res [][]int

    for a := 0; a < n; a++ {
        for a > 0 && a < n && nums[a - 1] == nums[a] {
            a++
        }

        for b := a + 1; b < n; b++ {
            for b > a + 1 && b < n && nums[b - 1] == nums[b] { 
                b++
            }

            c := b + 1
            d := n - 1
            for c < d {
                sum := nums[a] + nums[b] + nums[c] + nums[d]

                if sum > target {
                    d--
                } else if sum < target {
                    c++
                } else {
                    var list []int
                    list = append(list, nums[a], nums[b], nums[c], nums[d])
                    res = append(res, list)

                    for c < d && nums[c] == nums[c + 1] {
                        c++
                    }
                    for c < d && nums[d - 1] == nums[d] {
                        d--
                    }
                    c++
                    d--
                }
            }
        }

    }

    return res
}
