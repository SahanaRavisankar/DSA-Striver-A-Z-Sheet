class Solution {
    public int longestConsecutive(int[] nums) {
        int max = 0;
        Set<Integer> set = new HashSet<>();
        for (int n : nums) {
            set.add(n);
        }

        for (int n : set) {
            if (set.contains(n - 1))
                continue;
            int x = n;
            int l = 0;
            while (set.contains(x)) {
                x++;
                l++;
            }
            max = Math.max(max, l);
        }

        return max;
    }
}
