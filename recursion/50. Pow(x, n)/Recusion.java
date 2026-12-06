class Solution {
    public double myPow(double x, int n) {
        if (n < 0)
            return myPow(1 / x, -n);
        if (n == 0)
            return 1;
        if (n == 1)
            return x;
        return myPow(x, n / 2) * myPow(x, n / 2 + n % 2);
    }
}
