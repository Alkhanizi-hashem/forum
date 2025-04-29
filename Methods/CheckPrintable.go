package Methods

func CheckPrintable(str string) bool {
	for _, ch := range str {
		if ch < 32 || ch > 126 {
			return false
		}
	}
	return true
}
