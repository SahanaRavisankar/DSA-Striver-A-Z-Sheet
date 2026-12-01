public class Solution {
    public int findMaxConsecutiveOnes(int[] nums) {
        int max = 0;
        int sum = 0;

        for (int n : nums) {
            if (n == 0) {
                max = Math.max(max, sum);
                sum = 0;
            } else {
                sum += n;
            }
        }
        max = Math.max(max, sum);

        return max;
    }
}
