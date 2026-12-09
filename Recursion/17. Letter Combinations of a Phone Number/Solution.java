class Solution {

    private String getString(int digit) {
        if (digit == 2) {
            return "abc";
        } else if (digit == 3) {
            return "def";
        } else if (digit == 4) {
            return "ghi";
        } else if (digit == 5) {
            return "jkl";
        } else if (digit == 6) {
            return "mno";
        } else if (digit == 7) {
            return "pqrs";
        } else if (digit == 8) {
            return "tuv";
        } else {
            return "wxyz";
        }
    }

    public List<String> letterCombinations(String digits) {
        List<String> res = new ArrayList<>();
        solve(digits, new StringBuilder(), 0, digits.length(), res);
        return res;
    }

    private void solve(String digits, StringBuilder add, int i, int n, List<String> res) {
        if (i == n) {
            res.add(add.toString());
            return;
        }

        String get = getString(digits.charAt(i) - '0');
        for (int j = 0; j < get.length(); j++) {
            add.append(get.charAt(j));
            solve(digits, add, i + 1, n, res);
            add.deleteCharAt(add.length() - 1);
        }
    }
}
