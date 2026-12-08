class Solution {
    public List<List<Integer>> combinationSum3(int k, int n) {
        List<List<Integer>> res = new ArrayList<>();
        List<Integer> list = new ArrayList<>();
        solve(1, 0, k, n, res, list, 0);
        return res;
    }

    void solve(int idx, int sum, int k, int n, List<List<Integer>> res, List<Integer> list, int len) {
        if (len == k) {
            if (sum == n) {
                res.add(new ArrayList<>(list));
            }
            return;
        }

        for (int i = idx; i <= 9; i++) {
            list.add(i);
            solve(i + 1, sum + i, k, n, res, list, len + 1);
            list.remove(list.size() - 1);
        }
    }
}
