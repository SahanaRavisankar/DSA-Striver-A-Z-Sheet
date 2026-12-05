class Solution {
    public int mySqrt(int x) {
        int n = 0;

        for (; n <= x / 2 + 1; n++) {
            if ((long) n * n == x)
                return n;
            else if ((long) n * n > x) {
                return n - 1;
            }
        }

        return n;
    }
}
