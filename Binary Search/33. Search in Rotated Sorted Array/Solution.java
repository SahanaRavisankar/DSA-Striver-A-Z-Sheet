class Solution {
    public int search(int[] nums, int target) {
        int l = findMin(nums);
        int idx = binarySearch(nums, 0, l - 1, target);
        if (idx != -1)
            return idx;
        return binarySearch(nums, l, nums.length - 1, target);
    }

    private int findMin(int[] nums) {
        int l = 0, h = nums.length - 1;

        while (l < h) {
            int m = l + (h - l) / 2;
            if (nums[m] > nums[h]) {
                l = m + 1;
            } else {
                h = m;
            }
        }

        return l;
    }

    private int binarySearch(int[] nums, int l, int h, int t) {
        while (l <= h) {
            int mid = l + (h - l) / 2;
            if (nums[mid] == t) {
                return mid;
            } else if (nums[mid] < t) {
                l = mid + 1;
            } else {
                h = mid - 1;
            }
        }
        return -1;
    }
}
