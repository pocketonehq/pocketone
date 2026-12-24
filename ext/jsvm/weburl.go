package jsvm

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// The URL Standard's parser (https://url.spec.whatwg.org/), for the URL class (std/url.js). Go's net/url follows
// RFC 3986 instead: it refuses input browsers and Node accept, and doesn't normalize.

type webURL struct {
	scheme, user, pass string
	host               *string // nil: no host
	port               int     // -1: none, or the scheme's default
	opaque             bool    // the path is one opaque string (mailto:, data:)
	opaquePath         string
	path               []string
	query, fragment    *string
}

var errURL = errors.New("Invalid URL")

var specialPorts = map[string]int{"ftp": 21, "file": -1, "http": 80, "https": 443, "ws": 80, "wss": 443}

func (u *webURL) special() bool { _, ok := specialPorts[u.scheme]; return ok }

type urlState int

const (
	urlNone urlState = iota
	urlSchemeStart
	urlScheme
	urlNoScheme
	urlSpecialRelativeOrAuthority
	urlPathOrAuthority
	urlRelative
	urlRelativeSlash
	urlSpecialAuthoritySlashes
	urlSpecialAuthorityIgnoreSlashes
	urlAuthority
	urlHost
	urlHostname
	urlPort
	urlFile
	urlFileSlash
	urlFileHost
	urlPathStart
	urlPath
	urlOpaquePath
	urlQuery
	urlFragment
)

func isAlpha(c rune) bool    { return c|0x20 >= 'a' && c|0x20 <= 'z' }
func isDigit(c rune) bool    { return c >= '0' && c <= '9' }
func isHexDigit(c rune) bool { return isDigit(c) || (c|0x20 >= 'a' && c|0x20 <= 'f') }

// The percent-encode sets: which ASCII characters each part of a URL encodes, beside controls and non-ASCII.
const (
	setC0       = ""
	setFragment = " \"<>`"
	setQuery    = " \"#<>"
	setSpecialQ = setQuery + "'"
	setPath     = setQuery + "?^`{}"
	setUserinfo = setPath + "/:;=@[\\]|"
)

func percentEncode(b *strings.Builder, c rune, set string) {
	if c > 0x1f && c < 0x7f && strings.IndexByte(set, byte(c)) < 0 {
		b.WriteByte(byte(c))
		return
	}
	var buf [4]byte
	for _, x := range buf[:utf8.EncodeRune(buf[:], c)] {
		const hex = "0123456789ABCDEF"
		b.WriteByte('%')
		b.WriteByte(hex[x>>4])
		b.WriteByte(hex[x&15])
	}
}

func percentEncodeString(s, set string) string {
	var b strings.Builder
	for _, c := range s {
		percentEncode(&b, c, set)
	}
	return b.String()
}

func unhex(c byte) byte {
	switch {
	case c <= '9':
		return c - '0'
	default:
		return c | 0x20 - 'a' + 10
	}
}

func percentDecode(s string) []byte {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHexDigit(rune(s[i+1])) && isHexDigit(rune(s[i+2])) {
			out = append(out, unhex(s[i+1])<<4|unhex(s[i+2]))
			i += 2
			continue
		}
		out = append(out, s[i])
	}
	return out
}

func parseWebURL(input string, base *webURL) (*webURL, error) {
	input = strings.TrimFunc(input, func(c rune) bool { return c <= ' ' })
	u := &webURL{port: -1}
	if err := u.run(input, base, urlNone); err != nil {
		return nil, err
	}
	return u, nil
}

// run is the basic URL parser; override is the state a setter starts in.
func (u *webURL) run(input string, base *webURL, override urlState) error {
	input = strings.Map(func(c rune) rune {
		if c == '\t' || c == '\n' || c == '\r' {
			return -1
		}
		return c
	}, input)
	in := []rune(input)
	state := override
	if state == urlNone {
		state = urlSchemeStart
	}
	var buf strings.Builder
	atSeen, inBrackets, passSeen := false, false, false
	const eof = rune(-1)
	at := func(i int) rune {
		if i >= 0 && i < len(in) {
			return in[i]
		}
		return eof
	}
	set := func(s string) *string { return &s }

	for p := 0; ; p++ {
		c := at(p)
		switch state {
		case urlSchemeStart:
			if isAlpha(c) {
				buf.WriteRune(c | 0x20)
				state = urlScheme
			} else if override == urlNone {
				state = urlNoScheme
				p--
			} else {
				return errURL
			}

		case urlScheme:
			switch {
			case isAlpha(c):
				buf.WriteRune(c | 0x20)
			case isDigit(c) || c == '+' || c == '-' || c == '.':
				buf.WriteRune(c)
			case c == ':':
				s := buf.String()
				if override != urlNone {
					_, sp := specialPorts[s]
					if u.special() != sp || (s == "file" && (u.user != "" || u.pass != "" || u.port >= 0)) ||
						(u.scheme == "file" && (u.host == nil || *u.host == "")) {
						return nil
					}
					u.scheme = s
					if d, ok := specialPorts[s]; ok && d == u.port {
						u.port = -1
					}
					return nil
				}
				u.scheme = s
				buf.Reset()
				switch {
				case s == "file":
					state = urlFile
				case u.special() && base != nil && base.scheme == s:
					state = urlSpecialRelativeOrAuthority
				case u.special():
					state = urlSpecialAuthoritySlashes
				case at(p+1) == '/':
					state = urlPathOrAuthority
					p++
				default:
					u.opaque = true
					state = urlOpaquePath
				}
			case override == urlNone:
				buf.Reset()
				state = urlNoScheme
				p = -1
			default:
				return errURL
			}

		case urlNoScheme:
			switch {
			case base == nil || (base.opaque && c != '#'):
				return errURL
			case base.opaque:
				u.scheme, u.opaque, u.opaquePath, u.query = base.scheme, true, base.opaquePath, base.query
				u.fragment = set("")
				state = urlFragment
			case base.scheme != "file":
				state = urlRelative
				p--
			default:
				state = urlFile
				p--
			}

		case urlSpecialRelativeOrAuthority:
			if c == '/' && at(p+1) == '/' {
				state = urlSpecialAuthorityIgnoreSlashes
				p++
			} else {
				state = urlRelative
				p--
			}

		case urlPathOrAuthority:
			if c == '/' {
				state = urlAuthority
			} else {
				state = urlPath
				p--
			}

		case urlRelative:
			u.scheme = base.scheme
			switch {
			case c == '/':
				state = urlRelativeSlash
			case u.special() && c == '\\':
				state = urlRelativeSlash
			default:
				u.user, u.pass, u.host, u.port = base.user, base.pass, base.host, base.port
				u.path = append([]string(nil), base.path...)
				u.query = base.query
				if c == '?' {
					u.query = set("")
					state = urlQuery
				} else if c == '#' {
					u.fragment = set("")
					state = urlFragment
				} else if c != eof {
					u.query = nil
					u.shorten()
					state = urlPath
					p--
				}
			}

		case urlRelativeSlash:
			switch {
			case u.special() && (c == '/' || c == '\\'):
				state = urlSpecialAuthorityIgnoreSlashes
			case c == '/':
				state = urlAuthority
			default:
				u.user, u.pass, u.host, u.port = base.user, base.pass, base.host, base.port
				state = urlPath
				p--
			}

		case urlSpecialAuthoritySlashes:
			state = urlSpecialAuthorityIgnoreSlashes
			if c == '/' && at(p+1) == '/' {
				p++
			} else {
				p--
			}

		case urlSpecialAuthorityIgnoreSlashes:
			if c != '/' && c != '\\' {
				state = urlAuthority
				p--
			}

		case urlAuthority:
			switch {
			case c == '@':
				s := buf.String()
				if atSeen {
					s = "%40" + s
				}
				atSeen = true
				var user, pass strings.Builder
				for _, x := range s {
					if x == ':' && !passSeen {
						passSeen = true
						continue
					}
					if passSeen {
						percentEncode(&pass, x, setUserinfo)
					} else {
						percentEncode(&user, x, setUserinfo)
					}
				}
				u.user += user.String()
				u.pass += pass.String()
				buf.Reset()
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				if atSeen && buf.Len() == 0 {
					return errURL
				}
				p -= utf8.RuneCountInString(buf.String()) + 1
				buf.Reset()
				state = urlHost
			default:
				buf.WriteRune(c)
			}

		case urlHost, urlHostname:
			switch {
			case override != urlNone && u.scheme == "file":
				p--
				state = urlFileHost
			case c == ':' && !inBrackets:
				if buf.Len() == 0 || override == urlHostname {
					return errURL
				}
				h, err := parseURLHost(buf.String(), !u.special())
				if err != nil {
					return err
				}
				u.host = &h
				buf.Reset()
				state = urlPort
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\'):
				p--
				if u.special() && buf.Len() == 0 {
					return errURL
				}
				if override != urlNone && buf.Len() == 0 && (u.user != "" || u.pass != "" || u.port >= 0) {
					return errURL
				}
				h, err := parseURLHost(buf.String(), !u.special())
				if err != nil {
					return err
				}
				u.host = &h
				buf.Reset()
				state = urlPathStart
				if override != urlNone {
					return nil
				}
			default:
				if c == '[' {
					inBrackets = true
				} else if c == ']' {
					inBrackets = false
				}
				buf.WriteRune(c)
			}

		case urlPort:
			switch {
			case isDigit(c):
				buf.WriteRune(c)
			case c == eof || c == '/' || c == '?' || c == '#' || (u.special() && c == '\\') || override != urlNone:
				if buf.Len() > 0 {
					n := 0
					for _, d := range buf.String() {
						if n = n*10 + int(d-'0'); n > 65535 {
							return errURL
						}
					}
					u.port = n
					if d, ok := specialPorts[u.scheme]; ok && d == n {
						u.port = -1
					}
					buf.Reset()
					if override != urlNone {
						return nil
					}
				}
				if override != urlNone {
					return errURL
				}
				state = urlPathStart
				p--
			default:
				return errURL
			}

		case urlFile:
			u.scheme = "file"
			u.host = set("")
			switch {
			case c == '/' || c == '\\':
				state = urlFileSlash
			case base != nil && base.scheme == "file":
				u.host, u.query = base.host, base.query
				u.path = append([]string(nil), base.path...)
				if c == '?' {
					u.query = set("")
					state = urlQuery
				} else if c == '#' {
					u.fragment = set("")
					state = urlFragment
				} else if c != eof {
					u.query = nil
					if !startsWithDriveLetter(in, p) {
						u.shorten()
					} else {
						u.path = nil
					}
					state = urlPath
					p--
				}
			default:
				state = urlPath
				p--
			}

		case urlFileSlash:
			if c == '/' || c == '\\' {
				state = urlFileHost
				break
			}
			if base != nil && base.scheme == "file" {
				u.host = base.host
				if !startsWithDriveLetter(in, p) && len(base.path) > 0 && isNormalDriveLetter(base.path[0]) {
					u.path = append(u.path, base.path[0])
				}
			}
			state = urlPath
			p--

		case urlFileHost:
			if c == eof || c == '/' || c == '\\' || c == '?' || c == '#' {
				p--
				s := buf.String()
				if override == urlNone && isDriveLetter(s) {
					state = urlPath
				} else if s == "" {
					u.host = set("")
					if override != urlNone {
						return nil
					}
					state = urlPathStart
				} else {
					h, err := parseURLHost(s, !u.special())
					if err != nil {
						return err
					}
					if h == "localhost" {
						h = ""
					}
					u.host = &h
					if override != urlNone {
						return nil
					}
					buf.Reset()
					state = urlPathStart
				}
			} else {
				buf.WriteRune(c)
			}

		case urlPathStart:
			switch {
			case u.special():
				state = urlPath
				if c != '/' && c != '\\' {
					p--
				}
			case override == urlNone && c == '?':
				u.query = set("")
				state = urlQuery
			case override == urlNone && c == '#':
				u.fragment = set("")
				state = urlFragment
			case c != eof:
				state = urlPath
				if c != '/' {
					p--
				}
			case override != urlNone && u.host == nil:
				u.path = append(u.path, "")
			}

		case urlPath:
			slash := c == '/' || (u.special() && c == '\\')
			if c == eof || slash || (override == urlNone && (c == '?' || c == '#')) {
				seg := buf.String()
				if isDoubleDot(seg) {
					u.shorten()
					if !slash {
						u.path = append(u.path, "")
					}
				} else if isSingleDot(seg) {
					if !slash {
						u.path = append(u.path, "")
					}
				} else {
					if u.scheme == "file" && len(u.path) == 0 && isDriveLetter(seg) {
						seg = seg[:1] + ":"
					}
					u.path = append(u.path, seg)
				}
				buf.Reset()
				if c == '?' {
					u.query = set("")
					state = urlQuery
				}
				if c == '#' {
					u.fragment = set("")
					state = urlFragment
				}
			} else {
				percentEncode(&buf, c, setPath)
			}

		case urlOpaquePath:
			switch {
			case c == '?':
				u.opaquePath = buf.String()
				buf.Reset()
				u.query = set("")
				state = urlQuery
			case c == '#':
				u.opaquePath = buf.String()
				buf.Reset()
				u.fragment = set("")
				state = urlFragment
			case c == eof:
				u.opaquePath = buf.String()
			case c == ' ':
				if n := at(p + 1); n == '?' || n == '#' {
					buf.WriteString("%20")
				} else {
					buf.WriteByte(' ')
				}
			default:
				percentEncode(&buf, c, setC0)
			}

		case urlQuery:
			if (override == urlNone && c == '#') || c == eof {
				s := setQuery
				if u.special() {
					s = setSpecialQ
				}
				q := *u.query + percentEncodeString(buf.String(), s)
				u.query = &q
				buf.Reset()
				if c == '#' {
					u.fragment = set("")
					state = urlFragment
				}
			} else {
				buf.WriteRune(c)
			}

		case urlFragment:
			if c == eof {
				f := *u.fragment + buf.String()
				u.fragment = &f
			} else {
				percentEncode(&buf, c, setFragment)
			}
		}
		if c == eof && p >= len(in) {
			return nil
		}
	}
}

func (u *webURL) shorten() {
	if u.scheme == "file" && len(u.path) == 1 && isNormalDriveLetter(u.path[0]) {
		return
	}
	if len(u.path) > 0 {
		u.path = u.path[:len(u.path)-1]
	}
}

func isDriveLetter(s string) bool {
	return len(s) == 2 && isAlpha(rune(s[0])) && (s[1] == ':' || s[1] == '|')
}
func isNormalDriveLetter(s string) bool { return isDriveLetter(s) && s[1] == ':' }

func startsWithDriveLetter(in []rune, p int) bool {
	if p+1 >= len(in) || !isAlpha(in[p]) || (in[p+1] != ':' && in[p+1] != '|') {
		return false
	}
	return p+2 == len(in) || strings.ContainsRune("/\\?#", in[p+2])
}

func isSingleDot(s string) bool { return s == "." || strings.EqualFold(s, "%2e") }
func isDoubleDot(s string) bool {
	switch strings.ToLower(s) {
	case "..", ".%2e", "%2e.", "%2e%2e":
		return true
	}
	return false
}

// ---- hosts ----

const forbiddenHost = "\x00\t\n\r #/:<>?@[\\]^|"

// Domains as browsers read them: UTS #46 with mapping, no length or letter-digit-hyphen checks.
var urlIDNA = idna.New(idna.MapForLookup(), idna.Transitional(false), idna.StrictDomainName(false),
	idna.CheckHyphens(false), idna.CheckJoiners(true), idna.BidiRule(), idna.VerifyDNSLength(false))

func parseURLHost(s string, opaque bool) (string, error) {
	if strings.HasPrefix(s, "[") {
		if !strings.HasSuffix(s, "]") {
			return "", errURL
		}
		ip, ok := parseURLIPv6(s[1 : len(s)-1])
		if !ok {
			return "", errURL
		}
		return "[" + formatURLIPv6(ip) + "]", nil
	}
	if opaque {
		if strings.ContainsAny(s, forbiddenHost) {
			return "", errURL
		}
		return percentEncodeString(s, setC0), nil
	}
	d := decodeUTF8(percentDecode(s), true)
	ascii := true
	for i := 0; i < len(d); i++ {
		if d[i] >= 0x80 {
			ascii = false
		}
	}
	if l := strings.ToLower(d); ascii && !strings.Contains(l, "xn--") {
		d = l
	} else {
		var err error
		if d, err = urlIDNA.ToASCII(d); err != nil {
			return "", errURL
		}
	}
	if d == "" || strings.ContainsAny(d, forbiddenHost+"%\x7f") || strings.IndexFunc(d, func(c rune) bool { return c < 0x20 }) >= 0 {
		return "", errURL
	}
	if endsInNumber(d) {
		ip, ok := parseURLIPv4(d)
		if !ok {
			return "", errURL
		}
		return strconv.Itoa(int(ip>>24)) + "." + strconv.Itoa(int(ip>>16&255)) + "." + strconv.Itoa(int(ip>>8&255)) + "." + strconv.Itoa(int(ip&255)), nil
	}
	return d, nil
}

func endsInNumber(s string) bool {
	parts := strings.Split(s, ".")
	if parts[len(parts)-1] == "" {
		if len(parts) == 1 {
			return false
		}
		parts = parts[:len(parts)-1]
	}
	last := parts[len(parts)-1]
	if last != "" && strings.Trim(last, "0123456789") == "" {
		return true
	}
	_, ok := parseIPv4Number(last)
	return ok
}

// parseIPv4Number reads a decimal, octal (0…) or hex (0x…) number; one too large for an address comes back as 1<<40.
func parseIPv4Number(s string) (uint64, bool) {
	if s == "" {
		return 0, false
	}
	base := 10
	if len(s) >= 2 && (s[:2] == "0x" || s[:2] == "0X") {
		s, base = s[2:], 16
	} else if len(s) >= 2 && s[0] == '0' {
		s, base = s[1:], 8
	}
	if s == "" {
		return 0, true
	}
	if strings.ContainsAny(s, "+-_") {
		return 0, false
	}
	n, err := strconv.ParseUint(s, base, 64)
	if errors.Is(err, strconv.ErrRange) || (err == nil && n > 1<<40) {
		return 1 << 40, true
	}
	return n, err == nil
}

func parseURLIPv4(s string) (uint32, bool) {
	parts := strings.Split(s, ".")
	if parts[len(parts)-1] == "" && len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	if len(parts) > 4 {
		return 0, false
	}
	var ip uint64
	for i, p := range parts {
		n, ok := parseIPv4Number(p)
		if !ok {
			return 0, false
		}
		if i == len(parts)-1 {
			if n >= 1<<(8*(5-len(parts))) {
				return 0, false
			}
			ip += n
		} else {
			if n > 255 {
				return 0, false
			}
			ip += n << (8 * (3 - i))
		}
	}
	return uint32(ip), true
}

func parseURLIPv6(s string) (ip [8]uint16, ok bool) {
	piece, compress, p := 0, -1, 0
	at := func(i int) byte {
		if i < len(s) {
			return s[i]
		}
		return 0
	}
	if at(p) == ':' {
		if at(p+1) != ':' {
			return ip, false
		}
		p += 2
		piece++
		compress = piece
	}
	for p < len(s) {
		if piece == 8 {
			return ip, false
		}
		if s[p] == ':' {
			if compress >= 0 {
				return ip, false
			}
			p++
			piece++
			compress = piece
			continue
		}
		v, n := 0, 0
		for n < 4 && p < len(s) && isHexDigit(rune(s[p])) {
			v = v<<4 | int(unhex(s[p]))
			p++
			n++
		}
		if at(p) == '.' && p < len(s) {
			if n == 0 {
				return ip, false
			}
			p -= n
			if piece > 6 {
				return ip, false
			}
			seen := 0
			for p < len(s) {
				val := -1
				if seen > 0 {
					if s[p] != '.' || seen >= 4 {
						return ip, false
					}
					p++
				}
				if p >= len(s) || !isDigit(rune(s[p])) {
					return ip, false
				}
				for p < len(s) && isDigit(rune(s[p])) {
					d := int(s[p] - '0')
					switch {
					case val < 0:
						val = d
					case val == 0:
						return ip, false
					default:
						val = val*10 + d
					}
					if val > 255 {
						return ip, false
					}
					p++
				}
				ip[piece] = ip[piece]<<8 + uint16(val)
				seen++
				if seen == 2 || seen == 4 {
					piece++
				}
			}
			if seen != 4 {
				return ip, false
			}
			break
		}
		if p < len(s) {
			if s[p] != ':' {
				return ip, false
			}
			p++
			if p >= len(s) {
				return ip, false
			}
		}
		ip[piece] = uint16(v)
		piece++
	}
	if compress >= 0 {
		swaps := piece - compress
		piece = 7
		for piece != 0 && swaps > 0 {
			ip[piece], ip[compress+swaps-1] = ip[compress+swaps-1], ip[piece]
			piece--
			swaps--
		}
	} else if piece != 8 {
		return ip, false
	}
	return ip, true
}

func formatURLIPv6(ip [8]uint16) string {
	best, bestLen := -1, 1
	for i := 0; i < 8; i++ {
		n := 0
		for i+n < 8 && ip[i+n] == 0 {
			n++
		}
		if n > bestLen {
			best, bestLen = i, n
		}
		if n > 0 {
			i += n
		}
	}
	var b strings.Builder
	for i := 0; i < 8; i++ {
		if i == best {
			if i == 0 {
				b.WriteString("::")
			} else {
				b.WriteByte(':')
			}
			i += bestLen - 1
			continue
		}
		b.WriteString(strconv.FormatUint(uint64(ip[i]), 16))
		if i < 7 {
			b.WriteByte(':')
		}
	}
	return b.String()
}

// ---- output ----

func (u *webURL) pathname() string {
	if u.opaque {
		return u.opaquePath
	}
	if len(u.path) == 0 {
		return ""
	}
	return "/" + strings.Join(u.path, "/")
}

func (u *webURL) hostPort() string {
	if u.host == nil {
		return ""
	}
	if u.port >= 0 {
		return *u.host + ":" + strconv.Itoa(u.port)
	}
	return *u.host
}

func (u *webURL) href() string {
	s := u.scheme + ":"
	if u.host != nil {
		s += "//"
		if u.user != "" || u.pass != "" {
			s += u.user
			if u.pass != "" {
				s += ":" + u.pass
			}
			s += "@"
		}
		s += u.hostPort()
	} else if !u.opaque && len(u.path) > 1 && u.path[0] == "" {
		s += "/."
	}
	s += u.pathname()
	if u.query != nil {
		s += "?" + *u.query
	}
	if u.fragment != nil {
		s += "#" + *u.fragment
	}
	return s
}

func (u *webURL) origin() string {
	switch u.scheme {
	case "blob":
		if p, err := parseWebURL(u.pathname(), nil); err == nil && (p.scheme == "http" || p.scheme == "https") {
			return p.origin()
		}
	case "ftp", "http", "https", "ws", "wss":
		return u.scheme + "://" + u.hostPort()
	}
	return "null"
}

// parts is what the URL class reads: href, origin, protocol, username, password, host, hostname, port, pathname,
// search, hash.
func (u *webURL) parts() []any {
	port, hostname, search, hash := "", "", "", ""
	if u.port >= 0 {
		port = strconv.Itoa(u.port)
	}
	if u.host != nil {
		hostname = *u.host
	}
	if u.query != nil && *u.query != "" {
		search = "?" + *u.query
	}
	if u.fragment != nil && *u.fragment != "" {
		hash = "#" + *u.fragment
	}
	return []any{u.href(), u.origin(), u.scheme + ":", u.user, u.pass, u.hostPort(), hostname, port, u.pathname(), search, hash}
}

// setURLPart is what assigning url[name] = v does. A value the standard refuses leaves the URL as it was.
func setURLPart(href, name, v string) (*webURL, error) {
	u, err := parseWebURL(href, nil)
	if err != nil {
		return nil, err
	}
	noCreds := u.host == nil || *u.host == "" || u.scheme == "file"
	old := *u
	old.path = append([]string(nil), u.path...)
	keep := func(err error) (*webURL, error) {
		if err != nil {
			return &old, nil
		}
		return u, nil
	}
	cut := func(prefix string) *string {
		if v == "" {
			return nil
		}
		v = strings.TrimPrefix(v, prefix)
		empty := ""
		return &empty
	}
	switch name {
	case "protocol":
		return keep(u.run(v+":", nil, urlSchemeStart))
	case "username":
		if !noCreds {
			u.user = percentEncodeString(v, setUserinfo)
		}
	case "password":
		if !noCreds {
			u.pass = percentEncodeString(v, setUserinfo)
		}
	case "host", "hostname":
		if u.opaque {
			return u, nil
		}
		st := urlHost
		if name == "hostname" {
			st = urlHostname
		}
		err := u.run(v, nil, st)
		if err != nil && st == urlHost && u.host != nil && old.host != nil && *u.host != *old.host {
			return u, nil // "host:badport" still sets the host
		}
		return keep(err)
	case "port":
		if noCreds {
			return u, nil
		}
		if v == "" {
			u.port = -1
			return u, nil
		}
		return keep(u.run(v, nil, urlPort))
	case "pathname":
		if u.opaque {
			return u, nil
		}
		u.path = nil
		return keep(u.run(v, nil, urlPathStart))
	case "search":
		if u.query = cut("?"); u.query != nil {
			return keep(u.run(v, nil, urlQuery))
		}
	case "hash":
		if u.fragment = cut("#"); u.fragment != nil {
			return keep(u.run(v, nil, urlFragment))
		}
	}
	return u, nil
}
