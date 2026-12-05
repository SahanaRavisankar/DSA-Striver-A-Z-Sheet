class Solution {
    public int shipWithinDays(int[] weights, int days) {
        int high = 500 * weights.length;
        int res = -1;

        for (int i = high; i >= 1; i--) {
            int cnt = 0;
            int sum = 0;

            for (int wt : weights) {
                if (wt > i) {
                    cnt = days + 1;
                    break;
                }

                sum += wt;
                if (sum == i) {
                    cnt++;
                    sum = 0;
                } else if (sum > i) {
                    cnt++;
                    sum = wt;
                }
            }
            if (sum > 0) {
                cnt++;
            }

            if (cnt <= days) {
                res = i;
            }
        }

        return res;
    }
}
