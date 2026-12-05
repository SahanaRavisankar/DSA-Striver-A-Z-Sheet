class Solution {
    public int minDays(int[] bloomDay, int m, int k) {
        int low = 1;
        int high = -1;
        int res = -1;

        for (int n : bloomDay) {
            high = Math.max(high, n);
        }

        while (low <= high) {
            int mid = low + (high - low) / 2;
            int cnt = getCount(bloomDay, k, mid);

            if (cnt >= m) {
                res = mid;
                high = mid - 1;
            } else {
                low = mid + 1;
            }
        }

        return res;
    }

    private int getCount(int[] nums, int k, int day) {
        int cnt = 0;
        int n = nums.length;

        for (int i = 0; i < n; i++) {
            int k_ = 0;
            while (i < n && nums[i] <= day) {
                k_++;
                if (k_ == k)
                    break;
                i++;
            }

            if (k_ == k) 
                cnt++;
        }

        return cnt;
    }
}
