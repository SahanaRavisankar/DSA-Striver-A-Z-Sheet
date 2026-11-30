class Solution {
    public String longestCommonPrefix(String[] strs) {
        if (strs.length == 1) {
            return strs[0];
        }

        Arrays.sort(strs);
        int i = 0;
        StringBuilder res = new StringBuilder("");
        while (i < strs[0].length() && i < strs[strs.length - 1].length() && strs[0].charAt(i) == strs[strs.length - 1].charAt(i)) {
            res.append(strs[0].charAt(i));
            i++;
        }
        return res.toString();
    }
}
