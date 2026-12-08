func isAnagram(s string, t string) bool {
	sLetters := make(map[rune]int)
	tLetters := make(map[rune]int)

	for _, char := range s {
		sLetters[char]++
	}

	for _, char := range t {
		tLetters[char]++
	}

	return mapsEqual(sLetters, tLetters)
}

func mapsEqual[K, V comparable](m1, m2 map[K]V) bool {
	if len(m1) != len(m2) {
		return false
	}
	for k, v1 := range m1 {
		v2, ok := m2[k]
		if !ok || v1 != v2 {
			return false
		}
	}
	return true
}
