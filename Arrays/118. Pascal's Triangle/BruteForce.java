class Solution {
    public List<List<Integer>> generate(int numRows) {
        List<List<Integer>> res = new ArrayList<>();

        for (int row = 1; row <= numRows; row++) {
            List<Integer> list = new ArrayList<>();
            list.add(1);

            if (row == 1) {
                res.add(list);
                continue;
            }

            int size = res.get(row - 2).size();
            for (int i = 1; i < size; i++) {
                int sum = res.get(row - 2).get(i - 1) + res.get(row - 2).get(i);
                list.add(sum);
            }
            
            list.add(1);
            res.add(list);
        }

        return res;
    }
}
