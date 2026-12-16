func isValid(s string) bool {
	st := make([]byte, 0, len(s))
	for i := range s {
		switch s[i] {
			case ']', '}', ')':
				if len(st) == 0 {
					return false
				}
				if top := st[len(st)-1]; pair(top, s[i]) {
					st = st[:len(st)-1]
				} else {
					return false
				}
			case '[', '{', '(':
				st = append(st, s[i])
		}
	}
	return len(st) == 0
}

func pair(open, close byte)  bool {
	switch open {
		case '(':
			return close == ')'
		case '{':
			return close == '}'
		case '[':
			return close == ']'
	}
	return false
}
