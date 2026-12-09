package backend

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"slices"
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

	if !checkRomFooter(buffer) {
		return nil, errors.New("Invalid ROM footer")
	}

	return &romIO{
		contents: buffer,
		filename: filename,
	}, nil
}

var engachoFooter = []byte{
	0xea, 0x60, 0x10, 0x00,
	0xf0, 0x00, 0x1e, 0x00,
	0x01, 0x00, 0x03, 0x10,
	0x04, 0x00, // ignore the 2 byte checksum
}

func checkRomFooter(buffer []byte) bool {
	romFooterStart := len(buffer) - 16 // footer is 16 bytes
	romFooter := buffer[romFooterStart:romFooterStart + 14] // ignore the 2 byte checksum

	return slices.Equal(engachoFooter, romFooter)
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
