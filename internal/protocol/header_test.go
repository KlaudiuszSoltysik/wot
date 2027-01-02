package protocol

import (
	"bytes"
	"testing"
)

func TestHeaderMarshalTo(t *testing.T) {
	tests := []struct {
		name    string
		header  Header
		dstLen  int
		want    []byte
		wantErr error
	}{
		{
			name: "valid header",
			header: Header{
				Version: 1, MessageType: 2, Seq: 0x1234,
				Tick: 0x56789abc, PayloadLen: 0xdef0,
			},
			dstLen: HeaderSize,
			want: []byte{
				0x01, 0x02, 0x12, 0x34,
				0x56, 0x78, 0x9a, 0xbc,
				0xde, 0xf0, 0x00, 0x00,
			},
		},
		{
			name:    "short destination buffer",
			dstLen:  HeaderSize - 1,
			wantErr: ErrShortHeaderBuffer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := make([]byte, tt.dstLen)
			err := tt.header.MarshalTo(dst)
			if err != tt.wantErr {
				t.Fatalf("MarshalTo() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if !bytes.Equal(dst, tt.want) {
				t.Errorf("MarshalTo() bytes = % x, want % x", dst, tt.want)
			}
		})
	}
}

func TestUnmarshalHeader(t *testing.T) {
	tests := []struct {
		name       string
		src        []byte
		wantHeader Header
		wantErr    error
	}{
		{
			name: "valid header",
			src: []byte{
				0x01, 0x02, 0x12, 0x34,
				0x56, 0x78, 0x9a, 0xbc,
				0xde, 0xf0, 0x00, 0x00,
			},
			wantHeader: Header{
				Version: 1, MessageType: 2, Seq: 0x1234,
				Tick: 0x56789abc, PayloadLen: 0xdef0,
			},
		},
		{
			name:    "short source buffer",
			src:     []byte{0x01},
			wantErr: ErrShortHeaderBuffer,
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
			gotHeader, err := UnmarshalHeader(tt.src)
			if err != tt.wantErr {
				t.Fatalf("UnmarshalHeader() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if gotHeader != tt.wantHeader {
				t.Errorf("UnmarshalHeader() = %+v, want %+v", gotHeader, tt.wantHeader)
			}
		})
	}
}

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
