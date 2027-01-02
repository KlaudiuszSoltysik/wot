package protocol

import (
	"bytes"
	"testing"
)

func TestUnmarshalPacket(t *testing.T) {
	tests := []struct {
		name        string
		src         []byte
		wantHeader  Header
		wantPayload []byte
		wantErr     error
	}{
		{
			name: "empty payload",
			src: []byte{
				0x01, 0x02, 0x12, 0x34,
				0x56, 0x78, 0x9a, 0xbc,
				0x00, 0x00, 0x00, 0x00,
			},
			wantHeader: Header{
				Version: 1, MessageType: 2, Seq: 0x1234,
				Tick: 0x56789abc, PayloadLen: 0,
			},
			wantPayload: []byte{},
		},
		{
			name: "payload",
			src: []byte{
				0x01, 0x02, 0x12, 0x34,
				0x56, 0x78, 0x9a, 0xbc,
				0x00, 0x02, 0x00, 0x00,
				0xaa, 0xbb,
			},
			wantHeader: Header{
				Version: 1, MessageType: 2, Seq: 0x1234,
				Tick: 0x56789abc, PayloadLen: 2,
			},
			wantPayload: []byte{0xaa, 0xbb},
		},
		{
			name:    "short header",
			src:     []byte{0x01},
			wantErr: ErrShortHeaderBuffer,
		},
		{
			name: "payload shorter than declared",
			src: []byte{
				0x01, 0x02, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00,
				0x00, 0x02, 0x00, 0x00,
				0xaa,
			},
			wantErr: ErrPayloadLengthMismatch,
		},
		{
			name: "payload longer than declared",
			src: []byte{
				0x01, 0x02, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00,
				0x00, 0x01, 0x00, 0x00,
				0xaa, 0xbb,
			},
			wantErr: ErrPayloadLengthMismatch,
		},
		{
			name: "non-zero reserved byte",
			src: []byte{
				0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x01, 0x00,
			},
			wantErr: ErrNonZeroReserved,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotHeader, gotPayload, err := UnmarshalPacket(tt.src)
			if err != tt.wantErr {
				t.Fatalf("UnmarshalPacket() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if gotHeader != tt.wantHeader {
				t.Errorf("UnmarshalPacket() header = %+v, want %+v", gotHeader, tt.wantHeader)
			}
			if !bytes.Equal(gotPayload, tt.wantPayload) {
				t.Errorf("UnmarshalPacket() payload = %v, want %v", gotPayload, tt.wantPayload)
			}
		})
	}
}

func TestPacketMarshalTo(t *testing.T) {
	tests := []struct {
		name    string
		packet  Packet
		dstLen  int
		want    []byte
		wantErr error
	}{
		{
			name: "valid packet",
			packet: Packet{
				Header: Header{
					Version: 1, MessageType: 2, Seq: 0x1234,
					Tick: 0x56789abc,
				},
				Payload: []byte{0xaa, 0xbb},
			},
			dstLen: HeaderSize + 2,
			want: []byte{
				0x01, 0x02, 0x12, 0x34,
				0x56, 0x78, 0x9a, 0xbc,
				0x00, 0x02, 0x00, 0x00,
				0xaa, 0xbb,
			},
		},
		{
			name: "short destination buffer",
			packet: Packet{
				Header:  Header{PayloadLen: 2},
				Payload: []byte{0xaa, 0xbb},
			},
			dstLen:  HeaderSize + 1,
			wantErr: ErrShortPacketBuffer,
		},
		{
			name: "payload too large",
			packet: Packet{
				Payload: make([]byte, MaxPayloadSize+1),
			},
			dstLen:  HeaderSize + MaxPayloadSize + 1,
			wantErr: ErrPayloadTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := bytes.Repeat([]byte{0xcc}, tt.dstLen)
			before := append([]byte(nil), dst...)

			err := tt.packet.MarshalTo(dst)
			if err != tt.wantErr {
				t.Fatalf("MarshalTo() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				if !bytes.Equal(dst, before) {
					t.Errorf("MarshalTo() modified destination on error: got % x, want unchanged % x", dst, before)
				}
				return
			}

			if !bytes.Equal(dst, tt.want) {
				t.Errorf("MarshalTo() bytes = % x, want % x", dst, tt.want)
			}
		})
	}
}
