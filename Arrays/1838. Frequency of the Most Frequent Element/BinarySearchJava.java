class Solution {
    public int maxFrequency(int[] nums, int k) {
        int n = nums.length;
        Arrays.sort(nums);
        int count = 0;
        long[] prefix = new long[n];
        prefix[0] = nums[0];

        for (int i = 1; i < n; i++) {
            prefix[i] = prefix[i - 1] + nums[i];
        }

        for (int i = 0; i < n; i++) {
            count = Math.max(count, binarySearchIndex(i, nums, k, prefix));
        }

        return count;
    }

    int binarySearchIndex(int idx, int[] nums, int k, long[] prefix) {
        int l = 0, r = idx;
        int res = idx;

        while (l <= r) {
            int mid = l + (r - l) / 2;
            long prod = idx - mid + 1;
            prod *= nums[idx];
            long sum = mid > 0 ? prefix[idx] - prefix[mid - 1] : prefix[idx];

            if (prod - sum > k) {
                l = mid + 1;
            } else {
                res = mid;
                r = mid - 1;
            }
        }

        return idx - res + 1;
    }
}