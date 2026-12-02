class Solution {
    public int maxProduct(int[] nums) {
        int back = 1;
        int front = 1;
        int max = nums[0];
        int n = nums.length;

        for (int i = 0; i < n; i++) {
            front *= nums[i];
            back *= nums[n - 1 - i];
            max = Math.max(max, Math.max(front, back));
            if (front == 0) {
                front = 1;
            }
            if (back == 0) {
                back = 1;
            }
        }

        return max;
    }
}
