class Solution {
    public double myPow(double x, int n) {
        return n < 0 ? 1.0 / power(x, (long) -1 * n) : power(x, n);
    }

    private double power(double x, long n) {
        if (n == 0)
            return 1;
        if (n == 1)
            return x;
        
        return n % 2 == 0 ? power(x * x, n / 2) : x * power(x, n - 1);
    }
}
