class Solution {
    public int minEatingSpeed(int[] piles, int h) {
        int low = 1;
        int res = -1;
        int high = -1;
        for (int p : piles)
            high = Math.max(p, high);
        
        while (low <= high) {
            int mid = low + (high - low);
            long time = solve(piles, mid, h);
            if (time > h)
                low = mid + 1;
            else {
                res = mid;
                high = mid - 1;
            }
        }

        return res;
    }

    int solve(int[] nums, int m, int k) {
        int sum = 0;
        for (int n : nums) {
            sum += Math.ceil((double) n / m);
        }
        return sum;
    }
}
