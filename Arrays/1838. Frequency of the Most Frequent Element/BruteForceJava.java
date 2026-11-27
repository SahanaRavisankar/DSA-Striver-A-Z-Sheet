// Time Complexity: O(n^2)
// Space Complexity: O(1)

class Solution {
    public int maxFrequency(int[] nums, int k) {
        int count = 0;
        int n = nums.length;
        Arrays.sort(nums);

        for (int i = n - 1; i >= 0; i--) {
            int num = nums[i];
            int numFreq = 1;
            int k_ = k;

            for (int j = i - 1; j >= 0; j--) {
                if (nums[j] == num)
                    numFreq++;
                else if (num - nums[j] <= k_) {
                    k_ -= (num - nums[j]);
                    numFreq++;
                }

                if (num - nums[j] > k_)
                    break;
            }

            count = Math.max(numFreq, count);
        }
        
        return count;
    }
}