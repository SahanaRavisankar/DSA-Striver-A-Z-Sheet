class Solution {
    public int splitArray(int[] nums, int k) {
        int l = 0;
        int r = 0;
        for (int n : nums) {
            l = Math.max(l, n);
            r += n;
        }

        while (l <= r) {
            int mid = l + (r - l) / 2;
            if (check(nums, mid, k)) {
                l = mid + 1;
            } else {
                r = mid - 1;
            }
        }
        return l;
    }

    boolean check(int[] nums, int mid, int k) {
        int sum = 0;
        int split = 1;
        for (int n : nums) {
            if (n + sum > mid) {
                split++;
                sum = n;
            } else {
                sum += n;
            }
        }
        return split > k;
    }
}