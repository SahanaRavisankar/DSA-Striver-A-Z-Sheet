class Solution {
    public void merge(int[] nums1, int m, int[] nums2, int n) {
        if (n == 0) {
            return;
        } else if (m == 0) {
            merge(nums2, n, nums1, m);
        }

        int size = m + n;
        int j = 0;
        for (int i = m; i < size; i++) {
            nums1[i] = nums2[j++];
        }

        Arrays.sort(nums1);
    }
}
