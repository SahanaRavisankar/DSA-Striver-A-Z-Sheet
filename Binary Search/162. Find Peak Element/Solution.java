class Solution {
    public int findPeakElement(int[] nums) {
        int l = 0, r = nums.length - 1;
        while (l <= r) {
            int m = l + (r - l) / 2;
            int a = m - 1 == -1 ? Integer.MIN_VALUE : nums[m - 1];
            int b = m + 1 == nums.length ? Integer.MIN_VALUE : nums[m + 1];

            if (a < nums[m] && nums[m] > b) {
                return m;
            } else if (a < nums[m] && nums[m] < b) {
                l = m + 1;
            } else {
                r = m - 1;
            }
        }

        return nums.length - 1;
    }
}