package lrrp

import "github.com/USA-RedDragon/dmrgo/v2"

// MaxRequestIDLength is the longest request ID that the builders accept.
// location.Fix holds request IDs of this length.
const MaxRequestIDLength = 16

// SetTriggeredRequest makes m a Triggered Location Request for a periodic
// report every intervalSeconds, with request ID id, and returns nil. The
// request asks for the accuracy, the time, the speed and the heading with
// each position. It writes into m, which the caller owns, so a Message
// that lives in a struct or a package variable is reused for each request;
// id is not copied, so keep it unchanged until AppendBinary has run. It
// returns dmrgo.ErrNilReceiver for a nil m, ErrRequestID for an id of no
// octet or more than MaxRequestIDLength, and ErrInterval for an interval
// of 0; m is unchanged then.
func (m *Message) SetTriggeredRequest(id []byte, intervalSeconds uint32) error {
	if intervalSeconds == 0 {
		if m == nil {
			return dmrgo.ErrNilReceiver
		}
		return ErrInterval
	}
	if err := m.setRequest(DocumentTriggeredRequest, id); err != nil {
		return err
	}
	q := &m.Request
	q.Periodic, q.Interval, q.HasInterval = true, intervalSeconds, true
	return nil
}

// SetImmediateRequest makes m an Immediate Location Request for one
// report, with request ID id. It asks for the same fields as
// SetTriggeredRequest and returns the same errors, except ErrInterval.
func (m *Message) SetImmediateRequest(id []byte) error {
	return m.setRequest(DocumentImmediateRequest, id)
}

// SetStopRequest makes m a Triggered Location Stop Request for the request
// with ID id. It returns the same errors as SetImmediateRequest.
func (m *Message) SetStopRequest(id []byte) error {
	if m == nil {
		return dmrgo.ErrNilReceiver
	}
	if len(id) == 0 || len(id) > MaxRequestIDLength {
		return ErrRequestID
	}
	m.Document, m.Length = DocumentStopRequest, 0
	m.Request = Request{RequestID: id, HasRequestID: true}
	return nil
}

func (m *Message) setRequest(doc DocumentID, id []byte) error {
	if m == nil {
		return dmrgo.ErrNilReceiver
	}
	if len(id) == 0 || len(id) > MaxRequestIDLength {
		return ErrRequestID
	}
	m.Document, m.Length = doc, 0
	m.Request = Request{RequestID: id, HasRequestID: true, AccuracyAndTime: true, Speed: true, Direction: true}
	return nil
}
