class Solution {
    public int smallestDivisor(int[] nums, int threshold) {
        int high = 0;
        int res = 0;
        for (int num : nums) {
            high = Math.max(high, num);
        }

        for (int i = high; i >= 1; i--) {
            int sum = 0;
            for (int num : nums) {
                sum += Math.ceil((double) num / i);
            }
            if (sum <= threshold) {
                res = i;
            } else if (sum > threshold) {
                break;
            }
        }

        return res;
    }
}
