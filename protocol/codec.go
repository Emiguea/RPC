package protocol

import (
	"bytes"
	"encoding/gob"
	"io"
)

type Codec interface {
	Encode(v interface{}) ([]byte, error)
	Decode(data []byte, v interface{}) error
}

type GobCodec struct{}

func NewGobCodec() *GobCodec {
	return &GobCodec{}
}

func (c *GobCodec) Encode(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(v)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c *GobCodec) Decode(data []byte, v interface{}) error {
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)
	return dec.Decode(v)
}

type JSONCodec struct{}

func NewJSONCodec() *JSONCodec {
	return &JSONCodec{}
}

func (c *JSONCodec) Encode(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(v)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c *JSONCodec) Decode(data []byte, v interface{}) error {
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)
	return dec.Decode(v)
}

func GetCodec(serializeType byte) Codec {
	switch serializeType {
	case SerializeTypeGob:
		return NewGobCodec()
	case SerializeTypeJSON:
		return NewJSONCodec()
	default:
		return NewGobCodec()
	}
}

type Frame struct {
	Header *Header
	Body   []byte
}

func NewFrame(header *Header, body []byte) *Frame {
	return &Frame{
		Header: header,
		Body:   body,
	}
}

func (f *Frame) Encode() []byte {
	headerBytes := f.Header.Encode()
	frame := make([]byte, len(headerBytes)+len(f.Body))
	copy(frame, headerBytes)
	copy(frame[len(headerBytes):], f.Body)
	return frame
}

type FrameDecoder struct {
	reader io.Reader
	buf    []byte
}

func NewFrameDecoder(reader io.Reader) *FrameDecoder {
	return &FrameDecoder{
		reader: reader,
		buf:    make([]byte, 0),
	}
}

func (d *FrameDecoder) ReadFrame() (*Frame, error) {
	for {
		if len(d.buf) >= HeaderSize {
			header := &Header{}
			err := header.Decode(d.buf[:HeaderSize])
			if err != nil {
				if err == ErrInvalidMagicNumber {
					d.buf = d.buf[1:]
					continue
				}
				return nil, err
			}
			
			totalSize := HeaderSize + int(header.BodyLength)
			if len(d.buf) >= totalSize {
				frame := &Frame{
					Header: header,
					Body:   make([]byte, header.BodyLength),
				}
				copy(frame.Body, d.buf[HeaderSize:totalSize])
				d.buf = d.buf[totalSize:]
				return frame, nil
			}
		}
		
		temp := make([]byte, 1024)
		n, err := d.reader.Read(temp)
		if err != nil {
			return nil, err
		}
		d.buf = append(d.buf, temp[:n]...)
	}
}
