func isValid(s string) bool {
	st := make([]byte, 0, len(s))
	for i := range s {
		st = append(st, s[i])
		top := st[len(st)-1]
		if len(st) == 1 && (top == ']' || top == ')' || top == '}') {
			return false
		}
		switch top {
			case ']':
				if st[len(st)-2] != '[' {
					return false
				}
				st = st[:len(st)-2]
			case '}':
				if st[len(st)-2] != '{' {
					return false
				}
				st = st[:len(st)-2]
			case ')':
				if st[len(st)-2] != '(' {
					return false
				}
				st = st[:len(st)-2]
		}
	}
	return len(st) == 0
}
