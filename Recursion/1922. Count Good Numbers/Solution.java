class Solution {
    final int mod = (int) 1e9 + 7;
    public int countGoodNumbers(long n) {
        long a = ((n + 1) / 2);
        long b = (n / 2);
        long res = (findPower(5, a) * findPower(4, b)) % mod;
        return (int) res;
    }

    long findPower(int a, long b) {
        if (b == 0) {
            return 1;
        }

        long half = findPower(a, b / 2);
        long res = (half * half) % mod;
        
        if (b % 2 == 1) {
            res = (res * a) % mod;
        }

        return res;
    }
}
