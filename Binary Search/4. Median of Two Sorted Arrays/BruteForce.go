func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
    m := len(nums1); n := len(nums2);
    i := 0; j := 0; k := 0;
    el1 := -1; el2 := -1;
    idx1 := (m + n) / 2 - 1
    idx2 := (m + n) / 2

    for i < m && j < n {
        if nums1[i] < nums2[j] {
            if idx1 == k {
                el1 = nums1[i]
            }
            if idx2 == k {
                el2 = nums1[i]
            }
            i++
        } else {
            if idx1 == k {
                el1 = nums2[j]
            }
            if idx2 == k {
                el2 = nums2[j]
            }
            j++
        }
        k++
    }

    for i < m {
        if idx1 == k {
            el1 = nums1[i]
        }
        if idx2 == k {
            el2 = nums1[i]
        }
        i++
        k++
    }

    for j < n {
        if idx1 == k {
            el1 = nums2[j]
        }
        if idx2 == k {
            el2 = nums2[j]
        }
        j++
        k++
    }

    if (m + n) % 2 == 0 {
        return (float64(el1) + float64(el2)) / 2
    }
    return float64(el2)
}
