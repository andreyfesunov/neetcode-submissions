func shipWithinDays(weights []int, days int) int {
    res := 0
    for _, w := range weights {
        if w > res {
            res = w
        }
    }

    for {
        ships := 1
        cap := res
        for _, w := range weights {
            if cap-w < 0 {
                ships++
                cap = res
            }
            cap -= w
        }
        if ships <= days {
            return res
        }
        res++
    }
}