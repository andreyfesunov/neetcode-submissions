func backspaceCompare(s string, t string) bool {
    convert := func(str string) string {
        res := []byte{}
        for i := 0; i < len(str); i++ {
            if str[i] == '#' {
                if len(res) > 0 {
                    res = res[:len(res)-1]
                }
            } else {
                res = append(res, str[i])
            }
        }
        return string(res)
    }
    return convert(s) == convert(t)
}