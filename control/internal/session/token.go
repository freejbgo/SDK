package session

// ValidConsoleToken reports whether token is exactly 64 lowercase hex digits.
func ValidConsoleToken(token string) bool {
	if len(token) != 64 {
		return false
	}
	for i := 0; i < 64; i++ {
		c := token[i]
		if c >= '0' && c <= '9' {
			continue
		}
		if c >= 'a' && c <= 'f' {
			continue
		}
		return false
	}
	return true
}
