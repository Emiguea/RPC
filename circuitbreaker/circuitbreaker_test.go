package protocol_test

import (
	"bytes"
	"testing"

	"github.com/rpc-framework/protocol"
)

func TestHeader_EncodeDecode(t *testing.T) {
	header := &protocol.Header{
		MagicNumber:   protocol.MagicNumber,
		Version:       protocol.Version,
		MessageType:   protocol.MessageTypeRequest,
		CompressType:  protocol.CompressTypeNone,
		SerializeType: protocol.SerializeTypeGob,
		Status:        0,
		SequenceID:    12345,
		BodyLength:    100,
	}

	encoded := header.Encode()

	decoded := &protocol.Header{}
	if err := decoded.Decode(encoded); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.MagicNumber != header.MagicNumber {
		t.Errorf("MagicNumber mismatch: expected %x, got %x", header.MagicNumber, decoded.MagicNumber)
	}
	if decoded.Version != header.Version {
		t.Errorf("Version mismatch: expected %d, got %d", header.Version, decoded.Version)
	}
	if decoded.MessageType != header.MessageType {
		t.Errorf("MessageType mismatch: expected %d, got %d", header.MessageType, decoded.MessageType)
	}
	if decoded.SequenceID != header.SequenceID {
		t.Errorf("SequenceID mismatch: expected %d, got %d", header.SequenceID, decoded.SequenceID)
	}
	if decoded.BodyLength != header.BodyLength {
		t.Errorf("BodyLength mismatch: expected %d, got %d", header.BodyLength, decoded.BodyLength)
	}
}

func TestHeader_InvalidMagicNumber(t *testing.T) {
	header := &protocol.Header{
		MagicNumber: 0x00,
	}

	encoded := header.Encode()

	decoded := &protocol.Header{}
	if err := decoded.Decode(encoded); err != protocol.ErrInvalidMagicNumber {
		t.Errorf("Expected ErrInvalidMagicNumber, got %v", err)
	}
}

func TestGobCodec_EncodeDecode(t *testing.T) {
	codec := protocol.NewGobCodec()

	type TestData struct {
		Name string
		Age  int
		Tags []string
	}

	original := &TestData{
		Name: "test",
		Age:  25,
		Tags: []string{"go", "rpc"},
	}

	encoded, err := codec.Encode(original)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	var decoded TestData
	if err := codec.Decode(encoded, &decoded); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	if decoded.Name != original.Name {
		t.Errorf("Name mismatch: expected %s, got %s", original.Name, decoded.Name)
	}
	if decoded.Age != original.Age {
		t.Errorf("Age mismatch: expected %d, got %d", original.Age, decoded.Age)
	}
	if len(decoded.Tags) != len(original.Tags) {
		t.Errorf("Tags length mismatch: expected %d, got %d", len(original.Tags), len(decoded.Tags))
	}
}

func TestFrame_EncodeDecode(t *testing.T) {
	header := protocol.NewRequestHeader(1, 10)
	body := []byte("test body data")

	frame := protocol.NewFrame(header, body)
	encoded := frame.Encode()

	var buf bytes.Buffer
	buf.Write(encoded)

	decoder := protocol.NewFrameDecoder(&buf)
	decodedFrame, err := decoder.ReadFrame()
	if err != nil {
		t.Fatalf("ReadFrame failed: %v", err)
	}

	if decodedFrame.Header.SequenceID != header.SequenceID {
		t.Errorf("SequenceID mismatch: expected %d, got %d", header.SequenceID, decodedFrame.Header.SequenceID)
	}

	if string(decodedFrame.Body) != string(body) {
		t.Errorf("Body mismatch: expected %s, got %s", string(body), string(decodedFrame.Body))
	}
}

func TestMessage_EncodeDecode(t *testing.T) {
	codec := protocol.NewGobCodec()

	request := &protocol.Request{
		ServiceName: "TestService",
		MethodName:  "TestMethod",
		Params:      []byte(`{"key": "value"}`),
	}

	requestBytes, err := codec.Encode(request)
	if err != nil {
		t.Fatalf("Encode request failed: %v", err)
	}

	var decodedRequest protocol.Request
	if err := codec.Decode(requestBytes, &decodedRequest); err != nil {
		t.Fatalf("Decode request failed: %v", err)
	}

	if decodedRequest.ServiceName != request.ServiceName {
		t.Errorf("ServiceName mismatch: expected %s, got %s", request.ServiceName, decodedRequest.ServiceName)
	}
	if decodedRequest.MethodName != request.MethodName {
		t.Errorf("MethodName mismatch: expected %s, got %s", request.MethodName, decodedRequest.MethodName)
	}

	response := &protocol.Response{
		ServiceMethod: "TestService.TestMethod",
		Error:         "",
		Reply:         []byte(`{"result": "success"}`),
	}

	responseBytes, err := codec.Encode(response)
	if err != nil {
		t.Fatalf("Encode response failed: %v", err)
	}

	var decodedResponse protocol.Response
	if err := codec.Decode(responseBytes, &decodedResponse); err != nil {
		t.Fatalf("Decode response failed: %v", err)
	}

	if decodedResponse.ServiceMethod != response.ServiceMethod {
		t.Errorf("ServiceMethod mismatch: expected %s, got %s", response.ServiceMethod, decodedResponse.ServiceMethod)
	}
}

func TestNewRequestHeader(t *testing.T) {
	header := protocol.NewRequestHeader(123, 100)

	if header.MagicNumber != protocol.MagicNumber {
		t.Errorf("MagicNumber mismatch: expected %x, got %x", protocol.MagicNumber, header.MagicNumber)
	}
	if header.MessageType != protocol.MessageTypeRequest {
		t.Errorf("MessageType mismatch: expected %d, got %d", protocol.MessageTypeRequest, header.MessageType)
	}
	if header.SequenceID != 123 {
		t.Errorf("SequenceID mismatch: expected %d, got %d", 123, header.SequenceID)
	}
	if header.BodyLength != 100 {
		t.Errorf("BodyLength mismatch: expected %d, got %d", 100, header.BodyLength)
	}
}

func TestNewResponseHeader(t *testing.T) {
	header := protocol.NewResponseHeader(456, 200, 1)

	if header.MessageType != protocol.MessageTypeResponse {
		t.Errorf("MessageType mismatch: expected %d, got %d", protocol.MessageTypeResponse, header.MessageType)
	}
	if header.SequenceID != 456 {
		t.Errorf("SequenceID mismatch: expected %d, got %d", 456, header.SequenceID)
	}
	if header.Status != 1 {
		t.Errorf("Status mismatch: expected %d, got %d", 1, header.Status)
	}
}

func TestNewHeartbeatHeader(t *testing.T) {
	header := protocol.NewHeartbeatHeader(789)

	if header.MessageType != protocol.MessageTypeHeartbeat {
		t.Errorf("MessageType mismatch: expected %d, got %d", protocol.MessageTypeHeartbeat, header.MessageType)
	}
	if header.SequenceID != 789 {
		t.Errorf("SequenceID mismatch: expected %d, got %d", 789, header.SequenceID)
	}
	if header.BodyLength != 0 {
		t.Errorf("BodyLength mismatch: expected %d, got %d", 0, header.BodyLength)
	}
}
