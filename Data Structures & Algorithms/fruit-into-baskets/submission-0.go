func totalFruit(fruits []int) int {
    count := make(map[int]int)
    l, total, res := 0, 0, 0

    for r := 0; r < len(fruits); r++ {
        count[fruits[r]]++
        total++

        for len(count) > 2 {
            f := fruits[l]
            count[f]--
            total--
            if count[f] == 0 {
                delete(count, f)
            }
            l++
        }
        if total > res {
            res = total
        }
    }
    return res
}