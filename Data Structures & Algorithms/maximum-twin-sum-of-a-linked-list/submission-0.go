/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func pairSum(head *ListNode) int {
    arr := []int{}
    cur := head

    for cur != nil {
        arr = append(arr, cur.Val)
        cur = cur.Next
    }

    i, j := 0, len(arr)-1
    res := 0
    for i < j {
        if arr[i]+arr[j] > res {
            res = arr[i] + arr[j]
        }
        i++
        j--
    }

    return res
}