func merge(nums1 []int, m int, nums2 []int, n int)  {
    if n == 0 {
        return
    } else if m == 0 {
        merge(nums2, n, nums1, m)
    }

    i := m - 1; j := n - 1; size := m + n - 1

    for size >= 0 {
        if i >= 0 && j >= 0 && nums1[i] >= nums2[j] {
            nums1[size] = nums1[i]
            i--
        } else if i >= 0 && j >= 0 && nums2[j] > nums1[i] {
            nums1[size] = nums2[j]
            j--
        } else if i >= 0 {
            nums1[size] = nums1[i]
            i--
        } else {
            nums1[size] = nums2[j]
            j--
        }
        size--
    }
}
