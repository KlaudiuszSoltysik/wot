package protocol

import (
	"encoding/binary"
	"errors"
)

const (
	HeaderSize     = 12
	MaxPayloadSize = 1<<16 - 1
)

var (
	ErrShortHeaderBuffer     = errors.New("protocol: buffer is shorter than header")
	ErrShortPacketBuffer     = errors.New("protocol: destination buffer is shorter than packet")
	ErrNonZeroReserved       = errors.New("protocol: reserved bytes in header are non-zero")
	ErrPayloadLengthMismatch = errors.New("protocol: payload length does not match header")
	ErrPayloadTooLarge       = errors.New("protocol: payload is too large for header length field")
)

type Header struct {
	Version     uint8
	MessageType uint8
	Seq         uint16
	Tick        uint32
	PayloadLen  uint16
}

func (h Header) MarshalTo(dst []byte) error {
	if len(dst) < HeaderSize {
		return ErrShortHeaderBuffer
	}

	dst[0] = h.Version
	dst[1] = h.MessageType
	binary.BigEndian.PutUint16(dst[2:4], h.Seq)
	binary.BigEndian.PutUint32(dst[4:8], h.Tick)
	binary.BigEndian.PutUint16(dst[8:10], h.PayloadLen)
	dst[10] = 0
	dst[11] = 0

	return nil
}

func UnmarshalHeader(src []byte) (Header, error) {
	if len(src) < HeaderSize {
		return Header{}, ErrShortHeaderBuffer
	}

	if src[10] != 0 || src[11] != 0 {
		return Header{}, ErrNonZeroReserved
	}

	h := Header{
		Version:     src[0],
		MessageType: src[1],
		Seq:         binary.BigEndian.Uint16(src[2:4]),
		Tick:        binary.BigEndian.Uint32(src[4:8]),
		PayloadLen:  binary.BigEndian.Uint16(src[8:10]),
	}

	return h, nil
}

type Packet struct {
	Header  Header
	Payload []byte
}

func (p Packet) MarshalTo(dst []byte) error {
	if len(p.Payload) > MaxPayloadSize {
		return ErrPayloadTooLarge
	}
	if len(dst) < HeaderSize+len(p.Payload) {
		return ErrShortPacketBuffer
	}

	header := p.Header
	header.PayloadLen = uint16(len(p.Payload))
	if err := header.MarshalTo(dst); err != nil {
		return err
	}
	copy(dst[HeaderSize:], p.Payload)
	
	return nil
}

func UnmarshalPacket(src []byte) (Header, []byte, error) {
	h, err := UnmarshalHeader(src)

	if err != nil {
		return Header{}, nil, err
	}

	if int(h.PayloadLen) != len(src[HeaderSize:]) {
		return Header{}, nil, ErrPayloadLengthMismatch
	}

	return h, src[HeaderSize:], nil
}
