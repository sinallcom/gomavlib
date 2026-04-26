package frame

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/bluenviron/gomavlib/v3/pkg/message"
	"github.com/bluenviron/gomavlib/v3/pkg/x25"
)

const (
	// V1MagicByte is the magic byte of a V1 frame.
	V1MagicByte = 0xFE
)

func peekAndDiscard(br *bufio.Reader, size int) ([]byte, error) {
	buf, err := br.Peek(size)
	if err != nil {
		return nil, err
	}
	br.Discard(size) //nolint:errcheck
	return buf, nil
}

// V1Frame is a Mavlink V1 frame.
type V1Frame struct {
	SequenceNumber byte
	SystemID       byte
	ComponentID    byte
	Message        message.Message
	Checksum       uint16

	// RawBytes is the original wire encoding captured by Reader.Read,
	// including magic + header + payload + checksum. Nil for frames
	// constructed by user code. See Frame.GetRawBytes for semantics.
	RawBytes []byte
}

// GetSystemID implements Frame.
func (f V1Frame) GetSystemID() byte {
	return f.SystemID
}

// GetComponentID implements Frame.
func (f V1Frame) GetComponentID() byte {
	return f.ComponentID
}

// GetSequenceNumber implements Frame.
func (f V1Frame) GetSequenceNumber() byte {
	return f.SequenceNumber
}

// GetMessage implements Frame.
func (f V1Frame) GetMessage() message.Message {
	return f.Message
}

// GetChecksum implements Frame.
func (f V1Frame) GetChecksum() uint16 {
	return f.Checksum
}

// GetRawBytes implements Frame.
func (f V1Frame) GetRawBytes() []byte {
	return f.RawBytes
}

// GenerateChecksum implements Frame.
func (f V1Frame) GenerateChecksum(crcExtra byte) uint16 {
	msg := f.GetMessage().(*message.MessageRaw)
	h := x25.New()

	h.Write([]byte{byte(len(msg.Payload))})
	h.Write([]byte{f.SequenceNumber})
	h.Write([]byte{f.SystemID})
	h.Write([]byte{f.ComponentID})
	h.Write([]byte{byte(msg.ID)})
	h.Write(msg.Payload)

	h.Write([]byte{crcExtra})

	return h.Sum16()
}

func (f *V1Frame) unmarshal(br *bufio.Reader, magicByte byte) error {
	// raw capture: magic + 5-byte header + payload + 2-byte checksum
	// Pre-size to the V1 worst case (1 + 5 + 255 + 2 = 263) and grow.
	f.RawBytes = make([]byte, 0, 263)
	f.RawBytes = append(f.RawBytes, magicByte)

	// header
	buf, err := peekAndDiscard(br, 5)
	if err != nil {
		return err
	}
	f.RawBytes = append(f.RawBytes, buf...)

	msgLen := buf[0]
	f.SequenceNumber = buf[1]
	f.SystemID = buf[2]
	f.ComponentID = buf[3]
	msgID := buf[4]

	// message
	var msgEncoded []byte
	if msgLen > 0 {
		msgEncoded = make([]byte, msgLen)
		_, err = io.ReadFull(br, msgEncoded)
		if err != nil {
			return err
		}
		f.RawBytes = append(f.RawBytes, msgEncoded...)
	}
	f.Message = &message.MessageRaw{
		ID:      uint32(msgID),
		Payload: msgEncoded,
	}

	// checksum
	buf, err = peekAndDiscard(br, 2)
	if err != nil {
		return err
	}
	f.RawBytes = append(f.RawBytes, buf...)
	f.Checksum = binary.LittleEndian.Uint16(buf)

	return nil
}

func (f V1Frame) marshalTo(buf []byte, msgEncoded []byte) (int, error) {
	if f.Message.GetID() > 0xFF {
		return 0, fmt.Errorf("cannot send a message with an ID greater than 255 with a V1 frame")
	}

	msgLen := len(msgEncoded)

	// header
	buf[0] = V1MagicByte
	buf[1] = byte(msgLen)
	buf[2] = f.SequenceNumber
	buf[3] = f.SystemID
	buf[4] = f.ComponentID
	buf[5] = byte(f.Message.GetID())
	n := 6

	// message
	if msgLen > 0 {
		n += copy(buf[n:], msgEncoded)
	}

	// checksum
	binary.LittleEndian.PutUint16(buf[n:], f.Checksum)
	n += 2

	return n, nil
}
