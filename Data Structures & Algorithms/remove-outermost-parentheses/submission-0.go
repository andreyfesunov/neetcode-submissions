func removeOuterParentheses(s string) string {
    res := make([]byte, 0, len(s))
    depth := 0
    for i := 0; i < len(s); i++ {
        c := s[i]
        if c == '(' {
            if depth > 0 {
                res = append(res, c)
            }
            depth++
        } else {
            depth--
            if depth > 0 {
                res = append(res, c)
            }
        }
    }
    return string(res)
}
