class Solution {
    public boolean isPalindrome(String s) {
        s = s.toLowerCase();
        int i = 0;
        int j = s.length() - 1;

        while (i < j) {
            while (i < j && !isCharacter(s.charAt(i)))
                i++;
            while (i < j && !isCharacter(s.charAt(j)))
                j--;
            
            if (i < j && isCharacter(s.charAt(i)) && isCharacter(s.charAt(j))) {
                if (s.charAt(i) != s.charAt(j))
                    return false;
                i++;
                j--;
            }
        }

        return true;
    }

    private boolean isCharacter(char ch) {
        return (ch >= 97 && ch <= 122) || (ch - '0' >= 0 && ch -'0' <= 9);
    }
}