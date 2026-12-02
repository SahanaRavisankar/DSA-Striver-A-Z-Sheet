class Solution {
    public void nextPermutation(int[] nums) {
        int n = nums.length;
        if (n == 1) {
            return;
        }

        int idx = -1;
        for (int i = n - 1; i > 0; i--) {
            if (nums[i - 1] < nums[i]) {
                idx = i - 1;
                break;
            }
        }

        if (idx != -1) {
            int idx_ = idx + 1;
            for (int i = idx + 1; i < n; i++) {
                if (nums[i] > nums[idx] && nums[i] <= nums[idx_]) {
                    idx_ = i;
                }
            }
            swap(nums, idx_, idx);
        }

        idx++;
        n--;
        while (idx < n) {
            swap(nums, idx, n);
            idx++;
            n--;
        }
    }

    private void swap(int[] nums, int i, int j) {
        nums[i] = nums[i] + nums[j];
        nums[j] = nums[i] - nums[j];
        nums[i] = nums[i] - nums[j];
    }
}
