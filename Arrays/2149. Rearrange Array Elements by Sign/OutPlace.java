class Solution {
    public int[] rearrangeArray(int[] nums) {
        int n = nums.length;
        int[] res = new int[n];

        int i = 0, j = 0;
        int k = 0;
        while (k < n) {
            while (i < n && nums[i] < 0) {
                i++;
            }
            res[k] = nums[i];
            i++;
            k++;
            
            while (j < n && nums[j] > 0) {
                j++;
            }
            res[k] = nums[j];
            j++;
            k++;
        }

        return res;
    }
}
