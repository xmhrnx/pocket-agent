package gguf

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
)

func ggufLen(r *bufio.Reader) (uint64, error) {
	var n uint64
	err := binary.Read(r, binary.LittleEndian, &n)
	return n, err
}

func readGGUFString(r *bufio.Reader) (string, error) {
	n, err := ggufLen(r)
	if err != nil {
		return "", err
	}
	if n > maxGGUFString {
		return "", fmt.Errorf("metadata string of %d bytes", n)
	}
	b := make([]byte, n)
	_, err = io.ReadFull(r, b)
	return string(b), err
}

// ggufSkip reads past one value of type typ.
func ggufSkip(r *bufio.Reader, typ uint32) error {
	switch typ {
	case ggufUint8, ggufInt8, ggufBool:
		_, err := r.Discard(1)
		return err
	case ggufUint16, ggufInt16:
		_, err := r.Discard(2)
		return err
	case ggufUint32, ggufInt32, ggufFloat32:
		_, err := r.Discard(4)
		return err
	case ggufUint64, ggufInt64, ggufFloat64:
		_, err := r.Discard(8)
		return err
	case ggufString:
		n, err := ggufLen(r)
		if err != nil {
			return err
		}
		if n > maxGGUFString {
			return fmt.Errorf("metadata string of %d bytes", n)
		}
		_, err = r.Discard(int(n))
		return err
	case ggufArray:
		var elem uint32
		if err := binary.Read(r, binary.LittleEndian, &elem); err != nil {
			return err
		}
		n, err := ggufLen(r)
		if err != nil {
			return err
		}
		for range n {
			if err := ggufSkip(r, elem); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unknown metadata type %d", typ)
}
