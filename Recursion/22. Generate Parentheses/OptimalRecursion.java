class Solution {
    public List<String> generateParenthesis(int n) {
        List<String> res = new ArrayList<>();
        solve("", n, 0, 0, res);
        return res;
    }

    private void solve(String s, int n, int open, int close, List<String> res) {
        if (open == n && close == n) {
            res.add(s);
            return;
        }

        if (open < n)
            solve(s + "(", n, open + 1, close, res);
        if (close < open && close < n)
            solve(s + ")", n, open, close + 1, res);
    }
}
