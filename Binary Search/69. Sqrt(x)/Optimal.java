class Solution {
    public int mySqrt(int x) {
        int l = 0, h = (x / 2) + 1;

        while (l <= h) {
            int n = l + (h - l) / 2;
            if ((long) n * n == x)
                return n;
            else if ((long) n * n < x) {
                l = n + 1;
            } else
                h = n - 1;
        }

        return l - 1;
    }
}
