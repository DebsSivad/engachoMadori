package backend

import (
	"bytes"
	"io"
	"os"
)

type RomIO interface {
	GetByteReader() *bytes.Reader
	WriteBytesAt([]byte, int64) (int, error)
}

type romIO struct {
	filename string
	contents []byte
	rom      *os.File
}

func NewRomIO(filename string) (*romIO, error) {
	f, err := os.OpenFile(filename, os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buffer, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	return &romIO{
		contents: buffer,
		filename: filename,
	}, nil
}

func (r *romIO) OpenFile() (*bytes.Reader, error) {
	f, err := os.OpenFile(r.filename, os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buffer, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(buffer), nil
}

func (r *romIO) GetByteReader() *bytes.Reader {
	return bytes.NewReader(r.contents)
}

func (r *romIO) WriteBytesAt(data []byte, addr int64) (int, error) {
	for i := 0; i < len(data); i++ {
		r.contents[int(addr)+i] = data[i]
	}
	return len(data), os.WriteFile(r.filename, r.contents, 0644)
}
