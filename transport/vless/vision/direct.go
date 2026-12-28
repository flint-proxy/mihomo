package vision

import (
	"bytes"

	N "github.com/metacubex/mihomo/common/net"
)

// After draining a record, tls.Conn.Read peeks at the next buffered byte and parses it as a TLS record
// if it is 0x15 (alert). Behind the direct frame that byte already belongs to the raw inner stream,
// so the frame must be consumed without letting tls.Conn drain its last record.
type directFrameReader struct {
	N.ExtendedReader
	input *bytes.Reader
}

func (vc *Conn) guardDirectRead() {
	if vc.readLastCommand == commandPaddingDirect && vc.input != nil {
		vc.ExtendedReader = &directFrameReader{vc.ExtendedReader, vc.input}
	}
}

// Read lets tls.Conn decrypt a record by reading one byte and takes the rest from its input buffer.
func (r *directFrameReader) Read(p []byte) (n int, err error) {
	if r.input.Len() == 0 {
		n, err = r.ExtendedReader.Read(p[:1])
	}
	if err == nil {
		m, _ := r.input.Read(p[n:])
		n += m
	}
	return
}
