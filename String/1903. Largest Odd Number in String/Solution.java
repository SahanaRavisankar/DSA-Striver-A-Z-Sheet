class Solution {
    public String largestOddNumber(String num) {
        int lastOddIndex = oddIndex(num);
        if (lastOddIndex == -1)
            return "";
        return num.substring(0, lastOddIndex + 1);
    }

    private int oddIndex(String num) {
        int i = num.length() - 1;
        while (i >= 0) {
            if ((num.charAt(i) - '0') % 2 == 1)
                return i;
            i--;
        }
        return i;
    }
}