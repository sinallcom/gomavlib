// Package frame contains frame definitions and a frame parser.
package frame

import (
	"bufio"

	"github.com/bluenviron/gomavlib/v3/pkg/message"
)

// Frame is the interface implemented by frames of every supported version.
type Frame interface {
	// returns the system id of the author of the frame.
	GetSystemID() byte

	// returns the component id of the author of the frame.
	GetComponentID() byte

	// returns the sequence number in the frame
	GetSequenceNumber() byte

	// returns the message wrapped in the frame.
	GetMessage() message.Message

	// returns the checksum of the frame.
	GetChecksum() uint16

	// generates the checksum of the frame.
	GenerateChecksum(byte) uint16

	// GetRawBytes returns the original wire encoding for frames produced by
	// Reader.Read. The returned slice is the on-wire frame including magic,
	// header, payload, checksum, and (for V2) any signature; it is captured
	// before any local re-encoding the reader may perform for messages with
	// string fields or trailing empty bytes. Returns nil for frames built by
	// user code via marshalTo.
	GetRawBytes() []byte

	unmarshal(*bufio.Reader, byte) error
	marshalTo([]byte, []byte) (int, error)
}
