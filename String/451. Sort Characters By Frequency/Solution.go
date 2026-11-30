func frequencySort(s string) string {
    store := make([]count, 128)
    for i := range len(s) {
        store[s[i]].char = s[i]
        store[s[i]].freq++
    }

    sort.Slice(store, func(i, j int) bool {
        return store[i].freq > store[j].freq
    })

    var str strings.Builder
    for _, i := range store {
        str.WriteString(strings.Repeat(string(i.char), i.freq))
    }

    return str.String()
}

type count struct {
    char byte
    freq int
}
