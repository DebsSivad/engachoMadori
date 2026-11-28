package backend

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

func GetPhysicalAddr(bytes []byte) (int64, error) {
	offset := binary.LittleEndian.Uint16(bytes[0:2])
	segment := binary.LittleEndian.Uint16(bytes[2:4]) >> 12 & 0xF
	return strconv.ParseInt(fmt.Sprintf("%1x%04x", segment, offset), 16, 64)
}

func decompressRun(layout []byte, lookback int, bytesToRead int) []byte {
	writeIdx := len(layout)
	readIdx := writeIdx - lookback

	if readIdx+bytesToRead < writeIdx {
		layout = append(layout, layout[readIdx:readIdx+bytesToRead]...)

		// run reads bytes it has written
	} else {
		runEnd := bytesToRead + readIdx
		for bytesToRead > 0 {
			bytesToRead -= writeIdx - readIdx
			if bytesToRead < 0 {
				layout = append(layout, layout[readIdx:runEnd]...)
			} else {
				layout = append(layout, layout[readIdx:]...)
			}
			readIdx = writeIdx
			writeIdx = len(layout)
		}
	}
	return layout
}

func DecompressData(bReader *bytes.Reader) ([]byte, int64, error) {
	var decompressedData []byte
	var bytesRead int64
	for {
		cmd, err := bReader.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		bytesRead++

		// termination cmd
		if cmd == 0x00 {
			break

			// 5f highest value in binary
		} else if cmd < 0x80 {
			// read next cmd bytes of data as is
			asIs := make([]byte, int(cmd))
			if _, err := bReader.Read(asIs); err != nil {
				return nil, 0, err
			}
			bytesRead += int64(len(asIs))

			decompressedData = append(decompressedData, asIs...)

		} else if cmd >= 0x80 && cmd < 0x90 {
			// read next two bytes
			args := make([]byte, 2)
			if _, err := bReader.Read(args); err != nil {
				return nil, 0, err
			}
			lookbackL := args[0]
			lookback := binary.BigEndian.Uint16([]byte{cmd, lookbackL}) & 0x0FFF
			bytesToRead := int(args[1] + 0x0A)
			bytesRead += 2

			decompressedData = decompressRun(decompressedData, int(lookback), bytesToRead)

		} else {
			// read next byte
			lookbackL, err := bReader.ReadByte()
			if err != nil {
				return nil, 0, err
			}
			lookback := binary.BigEndian.Uint16([]byte{cmd, lookbackL}) & 0x0FFF

			bytesToRead := int((cmd >> 0x04 & 0x07) + 0x02)
			bytesRead++

			decompressedData = decompressRun(decompressedData, int(lookback), bytesToRead)

		}
	}
	return decompressedData, bytesRead, nil
}
