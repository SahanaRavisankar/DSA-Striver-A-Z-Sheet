class Solution {
    public List<String> generateParenthesis(int n) {
        List<String> res = new ArrayList<>();
        if (n == 1 ) {
            res.add("()");
            return res;
        }

        List<String> temp = generateParenthesis(n - 1);
        for (String str : temp) {
            String s2 = "()" + str;
            String s1 = "(" + str + ")";
            String s3 = str + "()";

            Collections.addAll(res, s1, s2, s3);
        }
        String remove = "()".repeat(n);
        res.remove(remove);

        // Collections.sort(res);
        return res;
    }
}