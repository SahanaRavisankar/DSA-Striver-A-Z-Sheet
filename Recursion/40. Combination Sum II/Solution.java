class Solution {
    public List<List<Integer>> combinationSum2(int[] nums, int target) {
        List<List<Integer>> res = new ArrayList<>();
        List<Integer> list = new ArrayList<>();
        Arrays.sort(nums);
        int n = nums.length;

        solve(0, 0, nums, list, res, target, n);

        return res;
    }

    void solve(int i, int sum, int[] nums, List<Integer> list, List<List<Integer>> res, int target, int n) {
        if (sum >= target) {
            if (sum == target) {
                res.add(new ArrayList<>(list));
            }
            return;
        }

        for (int idx = i; idx < n; idx++) {
            if (idx > i && nums[idx] == nums[idx - 1])
                continue;
            if (sum + nums[idx] > target)
                break;
            
            list.add(nums[idx]);
            solve(idx + 1, sum + nums[idx], nums, list, res, target, n);
            list.remove(list.size() - 1);
        }
    }
}
