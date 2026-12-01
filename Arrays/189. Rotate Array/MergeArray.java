class Solution {
    public void rotate(int[] nums, int k) {
        int n = nums.length;
        k %= n;
        int[] first = Arrays.copyOfRange(nums, 0, n - k);
        int[] second = Arrays.copyOfRange(nums, n - k, n);
        int[] merged = IntStream.concat( Arrays.stream(second), Arrays.stream(first) ).toArray();
        System.arraycopy(merged, 0, nums, 0, n);
    }
}
