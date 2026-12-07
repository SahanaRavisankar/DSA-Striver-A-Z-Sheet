func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	m := len(nums1)
	n := len(nums2)
	if m > n {
		return findMedianSortedArrays(nums2, nums1)
	}

	l := 0
	r := m
	for l <= r {
		px := l + (r - l) / 2
		py := (m + n + 1) / 2 - px

		x1 := math.MinInt
		if px > 0 {
			x1 = nums1[px - 1]
		}

		x2 := math.MinInt
		if py > 0 {
			x2 = nums2[py - 1]
		}

        x3 := math.MaxInt
		if px < m {
			x3 = nums1[px]
		}

        x4 := math.MaxInt
		if py < n {
			x4 = nums2[py]
		}

		if x1 <= x4 && x2 <= x3 {
			if (m + n) % 2 == 1 {
				return math.Max(float64(x1), float64(x2))
			}
			return (math.Max(float64(x1), float64(x2)) + math.Min(float64(x3), float64(x4))) / 2
		}

        if x1 > x4 {
            r = px - 1
        } else {
            l = px + 1
        }
	}

    return -1
}
