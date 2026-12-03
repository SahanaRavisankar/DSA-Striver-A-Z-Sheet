class Solution {
    public int subarraySum(int[] nums, int k) {
        int res = 0;
        Map<Integer, Integer> map = new HashMap<>();
        map.put(0, 1);

        for (int i = 1; i < nums.length; i++)
            nums[i] += nums[i - 1];
        
        for (int n : nums) {
            if (map.containsKey(n - k))
                res += map.get(n - k);
            map.put(n, map.getOrDefault(n, 0) + 1);
        }

        return res;
    }
}
