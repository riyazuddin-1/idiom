package env

import (
	"os"
	"strings"
)

// Load reads key=value pairs from path (supporting quoted multiline values)
// and sets any variable not already present in the process environment.
func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	s := strings.ReplaceAll(string(data), "\r\n", "\n")
	for len(s) > 0 {
		s = strings.TrimLeft(s, " \t\n")
		if len(s) == 0 {
			break
		}
		if s[0] == '#' {
			if idx := strings.IndexByte(s, '\n'); idx >= 0 {
				s = s[idx+1:]
			} else {
				break
			}
			continue
		}

		eq := strings.IndexByte(s, '=')
		if eq < 0 {
			break
		}
		key := strings.TrimSpace(s[:eq])
		s = s[eq+1:]

		var val string
		if len(s) > 0 && (s[0] == '"' || s[0] == '\'') {
			quote := s[0]
			s = s[1:]
			if end := strings.IndexByte(s, quote); end >= 0 {
				val = s[:end]
				s = s[end+1:]
			} else {
				val = s
				s = ""
			}
			if nl := strings.IndexByte(s, '\n'); nl >= 0 {
				s = s[nl+1:]
			} else {
				s = ""
			}
		} else {
			if nl := strings.IndexByte(s, '\n'); nl >= 0 {
				val = strings.TrimSpace(s[:nl])
				s = s[nl+1:]
			} else {
				val = strings.TrimSpace(s)
				s = ""
			}
		}

		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}

	return nil
}
