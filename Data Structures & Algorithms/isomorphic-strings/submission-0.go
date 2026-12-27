func isIsomorphic(s string, t string) bool {
    helper := func(s, t string) bool {
        mp := make(map[byte]byte)
        for i := 0; i < len(s); i++ {
            if val, ok := mp[s[i]]; ok && val != t[i] {
                return false
            }
            mp[s[i]] = t[i]
        }
        return true
    }
    return helper(s, t) && helper(t, s)
}