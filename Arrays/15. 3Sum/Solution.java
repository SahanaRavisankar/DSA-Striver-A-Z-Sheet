class Solution {
    public List<List<Integer>> threeSum(int[] nums) {
        List<List<Integer>> res = new ArrayList<>();
        int i = 0;
        int n = nums.length;
        Arrays.sort(nums);

        while (i < n) {
            if ((i > 0 && nums[i - 1] != nums[i]) || i == 0) {
                twoSum(i + 1, n - 1, -nums[i], nums, res);
            }
            i++;
        }

        return res;
    }

    private void twoSum(int i, int j, int t, int[] nums, List<List<Integer>> res) {
        while (i < j) {
            if (nums[i] + nums[j] < t) {
                i++;
            } else if (nums[i] + nums[j] > t) {
                j--;
            } else {
                if (i + 1 < j && nums[i + 1] == nums[i]) {
                    i++;
                }
                if (j - 1 > i && nums[j - 1] == nums[j]) {
                    j--;
                }
                if ((i + 1 < j && nums[i] != nums[i + 1] && j - 1 > i && nums[j - 1] != nums[j]) || i + 1 == j) {
                    List<Integer> list = new ArrayList<>();
                    Collections.addAll(list, -t, nums[i], nums[j]);
                    res.add(list);
                    i++;
                    j--;
                }
            }
        }
    }
}
