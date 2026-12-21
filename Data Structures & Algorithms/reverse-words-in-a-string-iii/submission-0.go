func reverseWords(s string) string {
    words := strings.Split(s, " ")
    for i, word := range words {
        runes := []rune(word)
        for l, r := 0, len(runes)-1; l < r; l, r = l+1, r-1 {
            runes[l], runes[r] = runes[r], runes[l]
        }
        words[i] = string(runes)
    }
    return strings.Join(words, " ")
}