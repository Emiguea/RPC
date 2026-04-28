package protocol

const (
	MagicNumber byte = 0xAB
	Version     byte = 0x01
)

const (
	MessageTypeRequest  byte = 0x01
	MessageTypeResponse byte = 0x02
	MessageTypeHeartbeat byte = 0x03
)

const (
	CompressTypeNone byte = 0x00
	CompressTypeGzip byte = 0x01
)

const (
	SerializeTypeGob byte = 0x01
	SerializeTypeJSON byte = 0x02
)

type Header struct {
	MagicNumber    byte
	Version        byte
	MessageType    byte
	CompressType   byte
	SerializeType  byte
	Status         byte
	Reserved       [3]byte
	SequenceID     uint32
	BodyLength     uint32
}

const HeaderSize = 16

func (h *Header) Encode() []byte {
	buf := make([]byte, HeaderSize)
	buf[0] = h.MagicNumber
	buf[1] = h.Version
	buf[2] = h.MessageType
	buf[3] = h.CompressType
	buf[4] = h.SerializeType
	buf[5] = h.Status
	copy(buf[6:9], h.Reserved[:])
	
	buf[9] = byte(h.SequenceID >> 24)
	buf[10] = byte(h.SequenceID >> 16)
	buf[11] = byte(h.SequenceID >> 8)
	buf[12] = byte(h.SequenceID)
	
	buf[13] = byte(h.BodyLength >> 24)
	buf[14] = byte(h.BodyLength >> 16)
	buf[15] = byte(h.BodyLength >> 8)
	buf[16] = byte(h.BodyLength)
	
	return buf
}

func (h *Header) Decode(buf []byte) error {
	if len(buf) < HeaderSize {
		return ErrInvalidHeader
	}
	
	if buf[0] != MagicNumber {
		return ErrInvalidMagicNumber
	}
	
	h.MagicNumber = buf[0]
	h.Version = buf[1]
	h.MessageType = buf[2]
	h.CompressType = buf[3]
	h.SerializeType = buf[4]
	h.Status = buf[5]
	copy(h.Reserved[:], buf[6:9])
	
	h.SequenceID = uint32(buf[9])<<24 | uint32(buf[10])<<16 | uint32(buf[11])<<8 | uint32(buf[12])
	h.BodyLength = uint32(buf[13])<<24 | uint32(buf[14])<<16 | uint32(buf[15])<<8 | uint32(buf[16])
	
	return nil
}

func NewRequestHeader(sequenceID uint32, bodyLength uint32) *Header {
	return &Header{
		MagicNumber:   MagicNumber,
		Version:       Version,
		MessageType:   MessageTypeRequest,
		CompressType:  CompressTypeNone,
		SerializeType: SerializeTypeGob,
		Status:        0,
		SequenceID:    sequenceID,
		BodyLength:    bodyLength,
	}
}

func NewResponseHeader(sequenceID uint32, bodyLength uint32, status byte) *Header {
	return &Header{
		MagicNumber:   MagicNumber,
		Version:       Version,
		MessageType:   MessageTypeResponse,
		CompressType:  CompressTypeNone,
		SerializeType: SerializeTypeGob,
		Status:        status,
		SequenceID:    sequenceID,
		BodyLength:    bodyLength,
	}
}

func NewHeartbeatHeader(sequenceID uint32) *Header {
	return &Header{
		MagicNumber:   MagicNumber,
		Version:       Version,
		MessageType:   MessageTypeHeartbeat,
		CompressType:  CompressTypeNone,
		SerializeType: SerializeTypeGob,
		Status:        0,
		SequenceID:    sequenceID,
		BodyLength:    0,
	}
}
