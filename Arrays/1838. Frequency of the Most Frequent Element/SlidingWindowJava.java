class Solution {
    public int maxFrequency(int[] nums, int k) {
        int count = 0;
        int n = nums.length;
        Arrays.sort(nums);

        long[] prefix = new long[n];
        prefix[0] = nums[0];

        for (int i = 1; i < n; i++)
            prefix[i] = prefix[i - 1] + nums[i];

        int i = 0, j = 0;
        while (i < n) {
            long total = i - j + 1;
            total *= nums[i];
            long sum = j > 0 ? prefix[i] - prefix[j - 1] : prefix[i];
            if (total - sum <= k) {
                count = Math.max(count, i - j + 1);
                i++;
            } else {
                j++;
            }
        }
        
        return count;
    }
}