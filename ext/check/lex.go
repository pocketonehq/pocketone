package check

import "strings"

// blank writes s as spaces, keeping its line breaks, so offsets and line numbers stay the same.
func blank(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ { // bytes, not runes: a longer character takes as many spaces
		if s[i] == '\n' {
			b.WriteByte('\n')
		} else {
			b.WriteByte(' ')
		}
	}
}

// templateCode keeps only the code inside an EJS template's <% %> tags; the rest (HTML, text) becomes spaces.
// "<%%" is a literal "<%" and stays text.
func templateCode(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for {
		i := strings.Index(s, "<%")
		if i < 0 {
			blank(&b, s)
			return b.String()
		}
		if strings.HasPrefix(s[i:], "<%%") {
			blank(&b, s[:i+3])
			s = s[i+3:]
			continue
		}
		blank(&b, s[:i+2])
		s = s[i+2:]
		if s != "" && strings.ContainsRune("=-_#", rune(s[0])) {
			comment := s[0] == '#'
			b.WriteByte(' ')
			s = s[1:]
			if comment {
				end := strings.Index(s, "%>")
				if end < 0 {
					end = len(s)
				}
				blank(&b, s[:end])
				s = s[end:]
			}
		}
		end := strings.Index(s, "%>")
		if end < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:end])
		b.WriteString("; ") // "%>" ends a statement
		s = s[end+2:]
	}
}

// stripComments blanks JS comments, keeping strings, template literals and regex literals as they are. With
// blankStrings it blanks the inside of strings and template literals too (quotes kept), so a pattern for code can't
// match text in a string. It's a tokenizer, not a parser: enough to skip commented-out code.
func stripComments(s string, blankStrings bool) string {
	lit := func(b *strings.Builder, t string) {
		if !blankStrings || len(t) < 2 {
			b.WriteString(t)
			return
		}
		b.WriteByte(t[0])
		blank(b, t[1:len(t)-1])
		b.WriteByte(t[len(t)-1])
	}
	var b strings.Builder
	b.Grow(len(s))
	n := len(s)
	// prev is the last significant character written, for telling a regex literal from a division.
	var prev byte
	prevWord := ""
	for i := 0; i < n; {
		c := s[i]
		switch {
		case c == '/' && i+1 < n && s[i+1] == '/':
			j := strings.IndexByte(s[i:], '\n')
			if j < 0 {
				j = n - i
			}
			blank(&b, s[i:i+j])
			i += j
		case c == '/' && i+1 < n && s[i+1] == '*':
			j := strings.Index(s[i+2:], "*/")
			end := n
			if j >= 0 {
				end = i + 2 + j + 2
			}
			blank(&b, s[i:end])
			i = end
		case c == '\'' || c == '"':
			j := i + 1
			for j < n && s[j] != c && s[j] != '\n' {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			if j < n && s[j] == c {
				j++
			}
			if j > n {
				j = n
			}
			lit(&b, s[i:j])
			i, prev, prevWord = j, c, ""
		case c == '`':
			j := i + 1
			for j < n && s[j] != '`' {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			if j < n {
				j++
			}
			if j > n {
				j = n
			}
			lit(&b, s[i:j])
			i, prev, prevWord = j, c, ""
		case c == '/' && regexAllowed(prev, prevWord):
			j, inClass := i+1, false
			for j < n && s[j] != '\n' {
				if s[j] == '\\' {
					j += 2
					continue
				}
				if s[j] == '[' {
					inClass = true
				} else if s[j] == ']' {
					inClass = false
				} else if s[j] == '/' && !inClass {
					j++
					break
				}
				j++
			}
			if j > n {
				j = n
			}
			b.WriteString(s[i:j])
			i, prev, prevWord = j, '/', ""
		default:
			b.WriteByte(c)
			if isWordByte(c) {
				k := i
				for k < n && isWordByte(s[k]) {
					k++
				}
				b.WriteString(s[i+1 : k])
				prevWord, prev = s[i:k], 'a'
				i = k
				continue
			}
			if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
				prev, prevWord = c, ""
			}
			i++
		}
	}
	return b.String()
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// regexAllowed reports whether a "/" after prev (and the word prevWord) starts a regex literal rather than a division.
func regexAllowed(prev byte, prevWord string) bool {
	switch prevWord {
	case "return", "typeof", "case", "in", "of", "new", "delete", "void", "throw", "else", "do":
		return true
	case "":
	default:
		return false
	}
	if prev == 0 {
		return true
	}
	return strings.IndexByte("(,=:[!&|?{};+-*%<>~^", prev) >= 0
}
