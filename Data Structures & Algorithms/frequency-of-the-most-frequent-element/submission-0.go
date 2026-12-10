func maxFrequency(nums []int, k int) int {
    sort.Ints(nums)
    var total int64 = 0
    res, l := 0, 0

    for r := 0; r < len(nums); r++ {
        total += int64(nums[r])
        for int64(nums[r])*int64(r-l+1) > total+int64(k) {
            total -= int64(nums[l])
            l++
        }
        if r-l+1 > res {
            res = r - l + 1
        }
    }

    return res
}