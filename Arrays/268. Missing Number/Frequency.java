class Solution {
    public int missingNumber(int[] nums) {
        int n = nums.length;
        int[] set = new int[n + 1];
        for (int i = 0; i < n; i++)
            set[nums[i]]++;
        
        for (int i = 0; i <= n; i++) {
            if (set[i] == 0)
                return i;
        }

        return n + 1;
    }
}
