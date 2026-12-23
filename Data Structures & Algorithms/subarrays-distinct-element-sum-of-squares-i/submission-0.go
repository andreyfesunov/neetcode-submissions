func sumCounts(nums []int) int {
    n := len(nums)
    count := make([]int, n)
    last := make([]int, 101)
    for i := range last {
        last[i] = -1
    }
    cur, res := 0, 0
    for i := 0; i < n; i++ {
        for l := last[nums[i]] + 1; l <= i; l++ {
            cur += 2*count[l] + 1
            count[l]++
        }
        last[nums[i]] = i
        res += cur
    }
    return res
}