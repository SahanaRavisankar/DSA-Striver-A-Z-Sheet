class Solution {
    public void merge(int[] nums1, int m, int[] nums2, int n) {
        if (n == 0) {
            return;
        } else if (m == 0) {
            merge(nums2, n, nums1, m);
        }

        int size = m + n - 1;
        int i = m - 1, j = n - 1;
        while (size >= 0) {
            if (j >= 0 && i >= 0 && nums2[j] > nums1[i]) {
                nums1[size] = nums2[j];
                j--;
            } else if (j >= 0 && i >= 0 && nums2[j] <= nums1[i]) {
                nums1[size] = nums1[i];
                i--;
            } else if (i >= 0) {
                nums1[size] = nums1[i];
                i--;
            } else {
                nums1[size] = nums2[j];
                j--;
            }
            size--;
        }
    }
}
