class Solution {
    public double findMedianSortedArrays(int[] nums1, int[] nums2) {
        int i = 0, j = 0, k = 0;
        int m = nums1.length;
        int n = nums2.length;
        int idx1 = (m + n) / 2 - 1, el1 = -1;
        int idx2 = (m + n) / 2, el2 = -1;

        while (i < m && j < n) {
            if (nums1[i] < nums2[j]) {
                if (idx1 == k) {
                    el1 = nums1[i];
                }
                if (idx2 == k) {
                    el2 = nums1[i];
                }
                i++;
            } else {
                if (idx1 == k) {
                    el1 = nums2[j];
                }
                if (idx2 == k) {
                    el2 = nums2[j];
                }
                j++;
            }
            k++;
        }

        while (i < m) {
            if (idx1 == k) {
                el1 = nums1[i];
            }
            if (idx2 == k) {
                el2 = nums1[i];
            }
            i++;
            k++;
        }

        while (j < n) {
            if (idx1 == k) {
                el1 = nums2[j];
            }
            if (idx2 == k) {
                el2 = nums2[j];
            }
            j++;
            k++;
        }

        if ((m + n) % 2 == 0) {
            return ((double) el1 + el2) / 2;
        }
        return (double) el2;
    }
}
