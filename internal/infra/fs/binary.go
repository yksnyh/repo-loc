package fs

// IsBinary performs a cheap binary check.
// Rule: if NUL byte exists in the first chunk, treat as binary.
func IsBinary(b []byte) bool {
	for _, c := range b {
		if c == 0x00 {
			return true
		}
	}
	return false
}
