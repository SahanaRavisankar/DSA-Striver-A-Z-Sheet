class Solution {
    public int shipWithinDays(int[] weights, int days) {
        int low = 0;
        int high = 0;
        for (int wt : weights) {
            low = Math.max(low, wt);
            high += wt;
        }
        int res = -1;

        while (low <= high) {
            int mid = low + (high - low) / 2;
            int count = solve(weights, mid);
            if (count <= days) {
                high = mid - 1;
                res = mid;
            } else {
                low = mid + 1;
            }
        }

        return res;
    }

    int solve(int[] weights, int cap) {
        int cnt = 1;
        int sum = 0;

        for (int wt : weights) {
            if (wt + sum > cap) {
                cnt++;
                sum = wt;
            } else {
                sum += wt;
            }
        }

        return cnt;
    }
}
