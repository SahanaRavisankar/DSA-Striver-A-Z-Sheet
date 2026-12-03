class Solution {
    public int singleNonDuplicate(int[] nums) {
        int n = nums.length;
        if (n == 1) {
            return nums[0];
        }

        int i = 0;
        if (nums[n - 1] != nums[n - 2]) {
            return nums[n - 1];
        } else if (nums[0] != nums[1]) {
            return nums[0];
        }
        while (i < n) {
            if (i > 0 && i < n - 1 && nums[i] != nums[i -1] && nums[i] != nums[i + 1]) {
                return nums[i];
            }
            i++;
        }
        return nums[0];
    }
}
