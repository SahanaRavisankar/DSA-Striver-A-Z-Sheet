class Solution {
    public List<List<Integer>> subsets(int[] nums) {
        List<List<Integer>> res = new ArrayList<>();
        List<Integer> list = new ArrayList<>();

        solve(0, nums.length, res, list, nums);

        return res;
    }

    void solve(int i, int n, List<List<Integer>> res, List<Integer> list, int[] nums) {
        if (i == n) {
            res.add(new ArrayList<>(list));
            return;
        }

        solve(i + 1, n, res, list, nums);
        list.add(nums[i]);
        solve(i + 1, n, res, list, nums);
        list.remove(list.size() - 1);
    }
}
