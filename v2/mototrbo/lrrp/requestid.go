package lrrp

// SameRequestID reports whether a and b are the same request ID. A request
// ID is a number of octets, big-endian, that a radio echoes in its answers
// and reports as the long ID (token 0x22) or, for one octet, the short ID
// (token 0x23); a radio may send an ID in the other form than the request
// had. SameRequestID therefore compares the numbers, so the long ID 05 and
// the short ID 5 match, as do 0005 and 05. An empty ID matches nothing. It
// does not allocate.
func SameRequestID(a, b []byte) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for len(a) > 0 && a[0] == 0 {
		a = a[1:]
	}
	for len(b) > 0 && b[0] == 0 {
		b = b[1:]
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// MatchesRequestID reports whether the report or answer carries the request
// ID id, in the long or the short form, as SameRequestID compares them.
func (r *Report) MatchesRequestID(id []byte) bool {
	if r == nil {
		return false
	}
	if r.HasRequestID && SameRequestID(r.RequestID, id) {
		return true
	}
	if r.HasShortRequestID {
		short := [1]byte{r.ShortRequestID}
		return SameRequestID(short[:], id)
	}
	return false
}

// MatchesRequestID reports whether the request carries the request ID id,
// in the long or the short form, as SameRequestID compares them.
func (q *Request) MatchesRequestID(id []byte) bool {
	if q == nil {
		return false
	}
	if q.HasRequestID && SameRequestID(q.RequestID, id) {
		return true
	}
	if q.HasShortRequestID {
		short := [1]byte{q.ShortRequestID}
		return SameRequestID(short[:], id)
	}
	return false
}
