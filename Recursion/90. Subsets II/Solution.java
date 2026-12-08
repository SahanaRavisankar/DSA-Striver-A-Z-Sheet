class Solution {
    public List<List<Integer>> subsetsWithDup(int[] nums) {
        Arrays.sort(nums);
        int n = nums.length;
        List<List<Integer>> res = new ArrayList<>();
        List<Integer> list = new ArrayList<>();

        solve(0, res, list, nums, n);

        return res;
    }

    void solve(int i, List<List<Integer>> res, List<Integer> list, int[] nums, int n) {
        res.add(new ArrayList<>(list));

        for (int idx = i; idx < n; idx++) {
            if (idx > i && nums[idx - 1] == nums[idx])
                continue;
            list.add(nums[idx]);
            solve(idx + 1, res, list, nums, n);
            list.remove(list.size() - 1);
        }
    }
}