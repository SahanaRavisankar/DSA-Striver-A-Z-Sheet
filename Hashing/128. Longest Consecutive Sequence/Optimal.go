func longestConsecutive(nums []int) int {
    max := 0
    count := make(map[int]struct{})
    for _, num := range nums {
        count[num] = struct{}{}
    }

    for num := range count {
        if _, ok := count[num - 1]; ok {
            continue
        }
        l := 0
        x := num
        _, ok := count[x]
        for ok {
            l++
            x++
            _, ok = count[x]
        }

        max = int(math.Max(float64(max), float64(l)))
    }

    return max
}
