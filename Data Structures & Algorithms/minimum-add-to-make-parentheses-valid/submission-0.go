func minAddToMakeValid(s string) int {
    stack := []byte{}

    for i := 0; i < len(s); i++ {
        c := s[i]
        if c == ')' && len(stack) > 0 && stack[len(stack)-1] == '(' {
            stack = stack[:len(stack)-1]
        } else {
            stack = append(stack, c)
        }
    }

    return len(stack)
}