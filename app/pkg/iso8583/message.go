package iso8583

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// Message represents an ISO 8583 message.
// Fields values are raw data strings — encoding is handled by Marshal/Unmarshal.
type Message struct {
	MTI    string
	Fields map[int][]byte
}

// Marshal serializes an ISO 8583 Message into wire format:
// 4-byte ASCII MTI + 8-byte bitmap + fields in ascending order.
func Marshal(msg *Message) ([]byte, error) {
	if len(msg.MTI) != 4 {
		return nil, fmt.Errorf("MTI must be 4 characters, got %d", len(msg.MTI))
	}

	// Collect and sort field numbers.
	fieldNums := make([]int, 0, len(msg.Fields))
	for n := range msg.Fields {
		fieldNums = append(fieldNums, n)
	}
	sort.Ints(fieldNums)

	// Build bitmap: bit N (1-indexed from MSB) set means field N is present.
	var bitmap uint64
	for _, n := range fieldNums {
		if n < 1 || n > 64 {
			return nil, fmt.Errorf("field %d out of range 1-64", n)
		}
		bitmap |= 1 << (64 - n)
	}

	var buf []byte
	buf = append(buf, []byte(msg.MTI)...)

	bitmapBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(bitmapBytes, bitmap)
	buf = append(buf, bitmapBytes...)

	// Encode each field in ascending order.
	for _, n := range fieldNums {
		spec, ok := FieldRegistry[n]
		if !ok {
			return nil, fmt.Errorf("no spec for field %d", n)
		}

		encoded, err := EncodeField(spec, msg.Fields[n])
		if err != nil {
			return nil, fmt.Errorf("encoding field %d: %w", n, err)
		}
		buf = append(buf, encoded...)
	}

	return buf, nil
}

// Unmarshal deserializes wire-format bytes into an ISO 8583 Message.
func Unmarshal(data []byte) (*Message, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("data too short: need at least 12 bytes (MTI+bitmap), got %d", len(data))
	}

	msg := &Message{
		MTI:    string(data[0:4]),
		Fields: make(map[int][]byte),
	}

	bitmap := binary.BigEndian.Uint64(data[4:12])
	offset := 12

	// Iterate fields 1-64; decode those whose bit is set.
	for i := 1; i <= 64; i++ {
		mask := uint64(1) << (64 - i)
		if bitmap&mask == 0 {
			continue
		}

		spec, ok := FieldRegistry[i]
		if !ok {
			return nil, fmt.Errorf("no spec for field %d (present in bitmap)", i)
		}

		if offset >= len(data) {
			return nil, fmt.Errorf("truncated data at field %d", i)
		}

		value, n, err := DecodeField(spec, data[offset:])
		if err != nil {
			return nil, fmt.Errorf("decoding field %d: %w", i, err)
		}

		msg.Fields[i] = value
		offset += n
	}

	return msg, nil
}
