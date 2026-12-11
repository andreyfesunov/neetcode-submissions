func singleNonDuplicate(nums []int) int {
    l, r := 0, len(nums)-1

    for l <= r {
        m := l + (r-l)/2
        if (m-1 < 0 || nums[m-1] != nums[m]) &&
            (m+1 == len(nums) || nums[m] != nums[m+1]) {
            return nums[m]
        }

        leftSize := m
        if m-1 >= 0 && nums[m-1] == nums[m] {
            leftSize = m - 1
        }

        if leftSize%2 == 1 {
            r = m - 1
        } else {
            l = m + 1
        }
    }

    return -1
}