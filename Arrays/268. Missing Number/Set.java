class Solution {
    public int missingNumber(int[] nums) {
        Set<Integer> set = new HashSet<>();
        for (int n : nums)
            set.add(n);
        
        int n = nums.length;
        for (int i = 0; i <= n; i++) {
            if (!set.contains(i))
                return i;
        }

        return n + 1;
    }
}
