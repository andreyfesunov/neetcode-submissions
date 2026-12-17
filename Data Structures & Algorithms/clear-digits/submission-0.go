func clearDigits(s string) string {
    chars := []byte(s)
    i := 0
    for i < len(chars) {
        if chars[i] >= '0' && chars[i] <= '9' {
            chars = append(chars[:i-1], chars[i+1:]...)
            i--
        } else {
            i++
        }
    }
    return string(chars)
}