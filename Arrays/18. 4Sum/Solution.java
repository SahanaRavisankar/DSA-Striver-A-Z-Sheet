class Solution {
    public List<List<Integer>> fourSum(int[] nums, int target) {
        List<List<Integer>> res = new ArrayList<>();
        Arrays.sort(nums);
        int n = nums.length;

        for (int a = 0; a < n; a++) {
            while (a > 0 && a < n && nums[a - 1] == nums[a])
                a++;
            for (int b = a + 1; b < n; b++) {
                while (b > a + 1 && b < n && nums[b - 1] == nums[b])
                    b++;
                int c = b + 1;
                int d = n - 1;
                while (c < d) {
                    long sum = (long) nums[a] + nums[b] + nums[c] + nums[d];
                    if (sum > target)
                        d--;
                    else if (sum < target)
                        c++;
                    else {
                        List<Integer> list = new ArrayList<>();
                        Collections.addAll(list, nums[a], nums[b], nums[c], nums[d]);
                        res.add(list);
                        while (c < d && nums[c] == nums[c + 1])
                            c++;
                        while (c < d && nums[d - 1] == nums[d])
                            d--;
                        c++;
                        d--;
                    }
                }
            }
        }

        return res;
    }
}
