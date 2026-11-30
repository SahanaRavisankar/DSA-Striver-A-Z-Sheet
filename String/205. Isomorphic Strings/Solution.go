func isIsomorphic(s string, t string) bool {
    check := make(map[byte]byte)
    
    for i := 0; i < len(s); i++ {
        chs := s[i]
        cht := t[i]
        if _, ok := check[chs]; !ok {
            if !containsValue(check, cht) {
                check[chs] = cht
            } else {
                return false
            }
        } else {
            if check[chs] != cht {
                return false
            }
        }
    }

    return true
}

func containsValue(check map[byte]byte, cht byte) bool {
    for _, v := range check {
        if v == cht {
            return true
        }
    }
    return false
}
