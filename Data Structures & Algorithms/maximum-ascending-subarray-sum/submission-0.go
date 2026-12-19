func maxAscendingSum(nums []int) int {
    res := 0
    for i := 0; i < len(nums); i++ {
        curSum := nums[i]
        for j := i + 1; j < len(nums); j++ {
            if nums[j] <= nums[j-1] {
                break
            }
            curSum += nums[j]
        }
        if curSum > res {
            res = curSum
        }
    }
    return res
}