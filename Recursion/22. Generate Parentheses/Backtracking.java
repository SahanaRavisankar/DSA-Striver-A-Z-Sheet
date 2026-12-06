class Solution {
    public List<String> generateParenthesis(int n) {
        List<String> res = new ArrayList<>();
        solve("", 2 * n, res);
        return res;
    }

    private void solve(String s, int n, List<String> res) {
        if (s.length() == n) {
            if (check(s)) {
                res.add(s);
            }
            return;
        }

        solve(s + ")", n, res);
        solve(s + "(", n, res);
    }

    private boolean check(String s) {
        Stack<Character> stk = new Stack<>();
        for (Character ch : s.toCharArray()) {
            if (ch == ')') {
                if (stk.isEmpty())
                    return false;
                stk.pop();
            } else {
                stk.push(ch);
            }
        }
        return stk.isEmpty();
    }
}
