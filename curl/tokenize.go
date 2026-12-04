package curl

import (
	"fmt"
	"strconv"
	"strings"
)

// tokenize splits a shell-style curl command into words without executing it.
func tokenize(src string) ([]string, error) {
	var tokens []string
	var b strings.Builder
	started := false
	i := 0

	flush := func() {
		if started {
			tokens = append(tokens, b.String())
			b.Reset()
			started = false
		}
	}

	for i < len(src) {
		c := src[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' {
			flush()
			i++
			continue
		}
		if c == '\'' {
			end, content, err := scanSingleQuote(src, i)
			if err != nil {
				return nil, err
			}
			started = true
			b.WriteString(content)
			i = end
			continue
		}
		if c == '"' {
			end, content, err := scanDoubleQuote(src, i)
			if err != nil {
				return nil, err
			}
			started = true
			b.WriteString(content)
			i = end
			continue
		}
		if c == '$' && i+1 < len(src) && src[i+1] == '\'' {
			end, content, err := scanANSICQuote(src, i+1)
			if err != nil {
				return nil, err
			}
			started = true
			b.WriteString(content)
			i = end
			continue
		}
		if c == '\\' {
			if i+1 < len(src) {
				if src[i+1] == '\n' {
					i += 2
					continue
				}
				if src[i+1] == '\r' {
					i += 2
					if i < len(src) && src[i] == '\n' {
						i++
					}
					continue
				}
				b.WriteByte(src[i+1])
				started = true
				i += 2
				continue
			}
			b.WriteByte('\\')
			started = true
			i++
			continue
		}
		b.WriteByte(c)
		started = true
		i++
	}
	flush()
	return tokens, nil
}

func scanSingleQuote(src string, start int) (int, string, error) {
	rest := src[start+1:]
	end := strings.IndexByte(rest, '\'')
	if end < 0 {
		return 0, "", fmt.Errorf("unmatched single quote")
	}
	return start + 1 + end + 1, rest[:end], nil
}

func scanDoubleQuote(src string, start int) (int, string, error) {
	var b strings.Builder
	i := start + 1
	for i < len(src) {
		c := src[i]
		if c == '"' {
			return i + 1, b.String(), nil
		}
		if c == '\\' {
			if i+1 < len(src) {
				if src[i+1] == '\n' {
					i += 2
					continue
				}
				if src[i+1] == '\r' {
					i += 2
					if i < len(src) && src[i] == '\n' {
						i++
					}
					continue
				}
				if next := src[i+1]; next == '"' || next == '\\' || next == '$' || next == '`' {
					b.WriteByte(next)
					i += 2
					continue
				}
			}
			b.WriteByte('\\')
			i++
			continue
		}
		b.WriteByte(c)
		i++
	}
	return 0, "", fmt.Errorf("unmatched double quote")
}

func scanANSICQuote(src string, start int) (int, string, error) {
	var b strings.Builder
	i := start + 1 // start points at opening quote
	for i < len(src) {
		c := src[i]
		if c == '\'' {
			return i + 1, b.String(), nil
		}
		if c != '\\' {
			b.WriteByte(c)
			i++
			continue
		}
		if i+1 >= len(src) {
			return 0, "", fmt.Errorf("unmatched single quote")
		}
		i++
		c = src[i]
		switch c {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'v':
			b.WriteByte('\v')
		case 'a':
			b.WriteByte('\a')
		case '\\':
			b.WriteByte('\\')
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteByte('"')
		case '0':
			b.WriteByte(0)
			i += consumeOctalDigits(src, i+1, 3)
			continue
		case 'x':
			value, consumed, ok := scanHexEscape(src, i+1, 2)
			if !ok {
				return 0, "", fmt.Errorf("invalid \\x escape")
			}
			b.WriteByte(value)
			i += consumed
			continue
		default:
			if c >= '0' && c <= '7' {
				value, consumed := scanOctalEscape(src, i)
				b.WriteByte(value)
				i += consumed
				continue
			}
			// Shell ANSI-C unknown escapes drop the backslash.
			b.WriteByte(c)
		}
		i++
	}
	return 0, "", fmt.Errorf("unmatched single quote")
}

func consumeOctalDigits(src string, start, max int) int {
	n := 0
	for n < max && start+n < len(src) && src[start+n] >= '0' && src[start+n] <= '7' {
		n++
	}
	return n
}

func scanOctalEscape(src string, start int) (byte, int) {
	value := uint64(src[start] - '0')
	consumed := 1
	for consumed < 3 && start+consumed < len(src) && src[start+consumed] >= '0' && src[start+consumed] <= '7' {
		value = value*8 + uint64(src[start+consumed]-'0')
		consumed++
	}
	return byte(value & 0xff), consumed
}

func scanHexEscape(src string, start, max int) (byte, int, bool) {
	if start >= len(src) {
		return 0, 0, false
	}
	end := start
	for end < len(src) && end-start < max && isHex(src[end]) {
		end++
	}
	if end == start {
		return 0, 0, false
	}
	value, err := strconv.ParseUint(src[start:end], 16, 8)
	if err != nil {
		return 0, 0, false
	}
	return byte(value), end - start, true
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
