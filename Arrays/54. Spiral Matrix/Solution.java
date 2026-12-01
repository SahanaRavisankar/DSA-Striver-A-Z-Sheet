class Solution {
    public List<Integer> spiralOrder(int[][] matrix) {
        int m = matrix.length;
        int n = matrix[0].length;
        List<Integer> list = new ArrayList<>();
        int dir = 0;
        int t = 0, d = m - 1;
        int l = 0, r = n - 1;

        while (t <= d && l <= r) {
            if (dir == 0) {
                for (int i = l; i <= r; i++) {
                    list.add(matrix[t][i]);
                }
                t++;
            }

            if (dir == 1) {
                for (int i = t; i <= d; i++) {
                    list.add(matrix[i][r]);
                }
                r--;
            }

            if (dir == 2) {
                for (int i = r; i >= l; i--) {
                    list.add(matrix[d][i]);
                }
                d--;
            }

            if (dir == 3) {
                for (int i = d; i >= t; i--) {
                    list.add(matrix[i][l]);
                }
                l++;
            }

            dir = (dir + 1) % 4;
        }

        return list;
    }
}
