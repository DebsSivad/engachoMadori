package backend

import (
	"bytes"
	"encoding/binary"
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

func (r *romIO) GetByteReader() *bytes.Reader {
	return bytes.NewReader(r.contents)
}

func (r *romIO) CalculateChecksum() ([]byte, error) {
	var sum uint16
	// last two bytes of header aren't included in the checksum
	for i := 0; i < len(r.contents)-2; i++ {
		sum += uint16(r.contents[i])
	}
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, sum); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (r *romIO) WriteBytesAt(data []byte, addr int64) (int, error) {
	for i := 0; i < len(data); i++ {
		r.contents[int(addr)+i] = data[i]
	}
	checksum, err := r.CalculateChecksum()
	if err != nil {
		return 0, err
	}
	payload := append(r.contents[0:len(r.contents)-2], checksum...)
	return len(data), os.WriteFile(r.filename, payload, 0644)
}
