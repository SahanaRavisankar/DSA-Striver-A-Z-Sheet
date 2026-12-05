class Solution {
    public int smallestDivisor(int[] nums, int threshold) {
        int high = 0;
        int low = 1;
        for (int num : nums) {
            high = Math.max(high, num);
        }

        while (low <= high) {
            int mid = low + (high - low) / 2;
            int sum = getSum(nums, mid);

            if (sum <= threshold) {
                high = mid - 1;
            } else {
                low = mid + 1;
            }
        }

        return low;
    }

    private int getSum(int[] nums, int k) {
        int sum = 0;
        for (int n : nums) {
            sum += Math.ceil((double) n / k);
        }

        return sum;
    }
}
