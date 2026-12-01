283. Move Zeroesfunc moveZeroes(nums []int)  {
    i := 0
    j := 0
    n := len(nums)

    for i <= j && i < n && j < n {
        for i < n && nums[i] != 0 {
            i++
        }
        
        if j < i {
            j = i
        }
        
        for j < n && nums[j] == 0 {
            j++
        }

        if i < n && j < n {
            nums[i], nums[j] = nums[j], nums[i]
        }
    }
}
