package microblog

func Truncate(phrase string) string {
	runes := []rune(phrase)
	return string(runes[:min(5, len(runes))])
}
