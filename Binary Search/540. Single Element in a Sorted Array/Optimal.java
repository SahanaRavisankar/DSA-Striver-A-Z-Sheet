class Solution {
    public int singleNonDuplicate(int[] nums) {
        int n = nums.length;
        if (n == 1) {
            return nums[0];
        } else if (nums[0] != nums[1]) {
            return nums[0];
        } else if (nums[n - 1] != nums[n - 2]) {
            return nums[n - 1];
        }

        int i = 0, j = n - 1;
        while (i <= j) {
            int m = i + (j - i) / 2;
            if (m - 1 > 0 && m + 1 < n && nums[m - 1] != nums[m] && nums[m + 1] != nums[m]) {
                return nums[m];
            } else if ((m % 2 == 1 && m - 1 >= 0 && nums[m - 1] == nums[m]) || (m % 2 == 0 && m + 1 <= n && nums[m + 1] == nums[m])) {
                i = m + 1;
            } else {
                j = m - 1;
            }
        }

        return -1;
    }
}
