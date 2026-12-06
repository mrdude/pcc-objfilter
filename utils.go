package objfilter

func isIdentifier(ch rune, first bool) bool {
	if first {
		// don't allow leading digits
		return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '@' || ch == '_' || ch == '.'
	}
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '@' || ch == '_' || ch == '.'
}
