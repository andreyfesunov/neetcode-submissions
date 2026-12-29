func arrayStringsAreEqual(word1 []string, word2 []string) bool {
    s1 := strings.Join(word1, "")
    i := 0

    for _, w := range word2 {
        for _, c := range w {
            if i == len(s1) || rune(s1[i]) != c {
                return false
            }
            i++
        }
    }
    return i == len(s1)
}