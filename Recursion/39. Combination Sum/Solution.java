class Solution {
    public List<List<Integer>> combinationSum(int[] candidates, int target) {
        List<List<Integer>> res = new ArrayList<>();
        List<Integer> list = new ArrayList<>();
        int n = candidates.length;

        solve(0, list, res, candidates, target, n);

        return res;
    }

    void solve(int sum, List<Integer> list, List<List<Integer>> res, int[] nums, int t, int n) {
        if (sum >= t) {
            if (sum == t) {
                res.add(new ArrayList<>(list));
            }
            return;
        }

        for (int i = 0; i < n; i++) {
            if (list.size() == 0 || list.get(list.size() - 1) <= nums[i]) {
                list.add(nums[i]);
                solve(sum + nums[i], list, res, nums, t, n);
                list.remove(list.size() - 1);
            }
        }
    }
}
