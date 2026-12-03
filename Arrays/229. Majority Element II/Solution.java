class Solution {
    public List<Integer> majorityElement(int[] nums) {
        int c1 = 0, n1 = -1, c2 = 0, n2 = -1;
        for (int n : nums) {
            if (n == n1) {
                c1++;
            } else if (n == n2) {
                c2++;
            } else if (c1 == 0) {
                c1 = 1;
                n1 = n;
            } else if (c2 == 0) {
                c2 = 1;
                n2 = n;
            } else {
                c1--;
                c2--;
            }
        }

        List<Integer> res = new ArrayList<>();
        c1 = 0; c2 = 0;
        for (int n : nums) {
            if (n == n1) c1++;
            else if (n == n2) c2++;
        }

        int n = nums.length;
        if (c1 > n / 3) {
            res.add(n1);
        }
        if (c2 > n / 3) {
            res.add(n2);
        }

        return res;
    }
}
