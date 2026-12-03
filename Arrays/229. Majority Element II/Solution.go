func majorityElement(nums []int) []int {
    c1 := 0
    c2 := 0
    n1 := -1
    n2 := -1
    
    for _, n := range nums {
        if n1 == n {
            c1++
        } else if n2 == n {
            c2++
        } else if c1 == 0 {
            n1 = n
            c1 = 1
        } else if c2 == 0 {
            n2 = n
            c2 = 1
        } else {
            c1--
            c2--
        }
    }

    c1 = 0; c2 = 0
    for _, n := range nums {
        if n == n1 {
            c1++
        } else if n == n2 {
            c2++
        }
    }

    var res []int
    n := len(nums)
    if c1 > n / 3 {
        res = append(res, n1)
    }
    if c2 > n / 3 {
        res = append(res, n2)
    }

    return res
}
