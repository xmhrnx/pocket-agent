// Package gguf reads the model metadata needed by Pocket Agent.
package gguf

import (
	"bufio"
	"encoding/binary"
	"errors"
	"os"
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

// ChatTemplate reads the tokenizer.chat_template metadata of the GGUF
// file at path; "" when it has none.
func ChatTemplate(path string) (string, error) {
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
