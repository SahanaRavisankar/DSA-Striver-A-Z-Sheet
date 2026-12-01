class Solution {
    public int removeDuplicates(int[] nums) {
        int i = 0, j = 1, n = nums.length;
        while (i < n && j < n) {
            while (j < n && nums[i] == nums[j])
                j++;
            
            if (j < n && i + 1 < n) {
                i++;
                nums[i] = nums[j];
            }
        }

        return i + 1;
    }
}
