class Solution {
    public int[] searchRange(int[] nums, int target) {
        int n = nums.length;
        if (n == 0) {
            return new int[]{-1, -1};
        } else if (n == 1) {
            if (nums[0] == target) {
                return new int[]{0, 0};
            }
            return new int[]{-1, -1};
        }

        int lower = binarySearch(nums, target, true);
        int upper = binarySearch(nums, target, false);
        return new int[]{lower, upper};
    }

    int binarySearch(int[] nums, int t, boolean low) {
        int res = -1;
        int l = 0, h = nums.length - 1;
        while (l <= h) {
            int m = l + (h - l) / 2;
            if (low) {
                if (nums[m] >= t) {
                    res = m;
                    h = m - 1;
                } else {
                    l = m + 1;
                }
            } else {
                if (nums[m] <= t) {
                    res = m;
                    l = m + 1;
                } else {
                    h = m - 1;
                }
            }
        }
        return res == -1 || nums[res] != t ? -1 : res;
    }
}
