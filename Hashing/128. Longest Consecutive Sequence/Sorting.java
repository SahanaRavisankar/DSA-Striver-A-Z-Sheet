class Solution {
    public int longestConsecutive(int[] nums) {
        int n = nums.length;
        int l = 1;
        int max = 1;
        Arrays.sort(nums);

        for (int i = 1; i < n; i++) {
            if (nums[i - 1] + 1 == nums[i]) {
                l++;
            } else if (nums[i - 1] == nums[i]) {
                continue;
            } else {
                l = 1;
            }
            max = Math.max(max, l);
        }

        return max;
    }
}
