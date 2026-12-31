func maxDifference(s string) int {
    count := make([]int, 26)
    for _, c := range s {
        count[c-'a']++
    }

    res := -1 << 31
    for _, odd := range count {
        if odd == 0 || odd%2 == 0 {
            continue
        }
        for _, even := range count {
            if even == 0 || even%2 == 1 {
                continue
            }
            if odd-even > res {
                res = odd - even
            }
        }
    }
    return res
}