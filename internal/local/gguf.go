package local

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// GGUF metadata value types.
const (
	ggufUint8 = iota
	ggufInt8
	ggufUint16
	ggufInt16
	ggufUint32
	ggufInt32
	ggufFloat32
	ggufBool
	ggufString
	ggufArray
	ggufUint64
	ggufInt64
	ggufFloat64
)

// templateKey is the metadata key of a model's chat template.
const templateKey = "tokenizer.chat_template"

// maxGGUFString bounds a metadata string, so a damaged file can't make
// the reader allocate without limit.
const maxGGUFString = 16 << 20

// chatTemplate reads the tokenizer.chat_template metadata of the GGUF
// file at path; "" when it has none.
func chatTemplate(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	r := bufio.NewReaderSize(f, 64<<10)
	var head struct {
		Magic   [4]byte
		Version uint32
		Tensors uint64
		KVs     uint64
	}
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil {
		return "", err
	}
	if string(head.Magic[:]) != "GGUF" || head.Version < 2 {
		return "", errors.New("not a GGUF v2+ file")
	}
	for range head.KVs {
		key, err := readGGUFString(r)
		if err != nil {
			return "", err
		}
		var typ uint32
		if err := binary.Read(r, binary.LittleEndian, &typ); err != nil {
			return "", err
		}
		if key == templateKey && typ == ggufString {
			return readGGUFString(r)
		}
		if err := ggufSkip(r, typ); err != nil {
			return "", err
		}
	}
	return "", nil
}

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

// templateThinks reports whether a chat template has a thinking block
// the app can split out and switch: <think> tags, or Qwen3's
// enable_thinking switch.
func templateThinks(tmpl string) bool {
	return strings.Contains(tmpl, "<think>") || strings.Contains(tmpl, "enable_thinking")
}
