func merge(nums1 []int, m int, nums2 []int, n int)  {
    if n == 0 {
        return
    } else if m == 0 {
        merge(nums2, n, nums1, m)
    }

    j := 0
    for i := m; i < m + n; i++ {
        nums1[i] = nums2[j]
        j++
    }

    slices.Sort(nums1)
}
