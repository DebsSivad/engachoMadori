package backend

import (
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	LVL_T_START_ADDR int64 = 0xF8072 // start of training stages
	LVL_T_END_ADDR   int64 = 0xF9011

	LVL_T_ENTRY_SIZE  = 8
	LVL_T_ENTRY_COUNT = 500

	LVL_D_START_ADDR int64 = 0xC0000

	LVL_D_MAX_SIZE int64 = 0x10000

	ENTITY_T_ENTRY_SIZE  = 4
	ENTITY_T_ENTRY_COUNT = 10

	STEP_COUNT_IDX              = 40
	STEP_COUNT_OFFSET_START_IDX = 44

	LVL_T_POPULATED = "level_table_populated"
)

type Levels struct {
	RomIO     RomIO
	Table     map[string]map[string]level
	Directory string
}

type level struct {
	TableAddr int64
	DataAddr  int64
	Size      int64
	Layout    []int
	Entities  []entity
	StepCount int
	TileSet   byte
	Versus    bool
	Modified  bool
}

type entity struct {
	Id        byte
	LayoutIdx byte
}

type runDetails struct {
	ReadStartIdx int
	Length       int
}

var rowPadding = []byte{0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03}
var endPadding = []byte{
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
	0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03, 0x03,
}

var (
	RoomOrder           = []string{"14", "15", "16", "17", "18", "00", "01", "02", "03", "04", "05", "06", "07", "08", "09", "19", "0a", "0b", "0c", "0d", "0e", "0f", "10", "1a"}
	levelDataSize int64 = 0
)

func displayError(err error, errMessage string) {
	a := application.Get()
	slog.Error(err.Error())
	a.Dialog.Error().
		SetMessage(errMessage).
		Show()
}

func sanitizeLayout(layout []byte) []int {
	var trimmedLayout []byte
	for i := 0; len(trimmedLayout) < 56; i += 16 {
		trimmedLayout = append(trimmedLayout, layout[i:i+7]...)
	}

	convertedLayout := make([]int, len(trimmedLayout))
	for i, tileByte := range trimmedLayout {
		convertedLayout[i] = int(tileByte)
	}

	for i := range convertedLayout {
		if convertedLayout[i] < 3 {
			if i+7 < len(convertedLayout) && convertedLayout[i+7] == 3 {
				convertedLayout[i+7] = 4
			}
		}
	}

	return convertedLayout
}

func (l *Levels) CalculateRangeLayout(layout []int, pcIndex int, pcPresent bool) []int {
	for i, tile := range layout {
		if tile >= 2 {
			continue
		}
		if tile == 1 {
			layout[i] = 0
		}
	}

	if pcPresent {
		xOrigin := pcIndex % 7
		yOrigin := pcIndex / 7
		for i, tile := range layout {
			if tile >= 2 {
				continue
			}

			xTile := i % 7
			yTile := i / 7

			xDiff := xTile - xOrigin
			if xDiff < 0 {
				xDiff *= -1
			}

			yDiff := yTile - yOrigin
			if yDiff < 0 {
				yDiff *= -1
			}

			if xDiff+yDiff > 5 {
				layout[i] = 1
			}
		}
	}

	return layout
}

func (l *Levels) Revert(roomKey, levelKey string) *level {
	if lvl, found := l.Table[roomKey][levelKey]; found {
		levelDataSize -= lvl.Size
	}

	tableAddr, err := strconv.ParseInt(levelKey, 16, 64)
	if err != nil {
		displayError(err, "Failed to revert changes")
		return nil
	}

	lvl, err := l.fetchFromRom(tableAddr)
	if err != nil {
		displayError(err, "Failed to revert changes")
		return nil
	}

	levelDataSize += lvl.Size

	return &lvl
}

func (l *Levels) fetchFromRom(tableAddr int64) (level, error) {

	romData := l.RomIO.GetByteReader()
	tableEntry := make([]byte, LVL_T_ENTRY_SIZE)
	if _, err := romData.ReadAt(tableEntry, tableAddr); err != nil {
		return level{}, err
	}

	dataAddr, err := GetPhysicalAddr(tableEntry[0:4])
	if err != nil {
		return level{}, err
	}

	lvl, err := l.initLevel(dataAddr)
	if err != nil {
		return level{}, err
	}

	lvl.TableAddr = tableAddr
	lvl.DataAddr = dataAddr
	lvl.TileSet = tableEntry[4]
	return lvl, nil
}

func (l *Levels) initLevel(addr int64) (level, error) {

	romData := l.RomIO.GetByteReader()

	nonLayoutBytes := make([]byte, 44)
	if _, err := romData.ReadAt(nonLayoutBytes, addr); err != nil {
		return level{}, err
	}

	var entities []entity
	for i := 0; i < ENTITY_T_ENTRY_SIZE*ENTITY_T_ENTRY_COUNT; i += ENTITY_T_ENTRY_SIZE {

		id := nonLayoutBytes[i]
		entities = append(entities, entity{
			Id:        id,
			LayoutIdx: nonLayoutBytes[i+2] + nonLayoutBytes[i+3]*7,
		})
	}

	stepCount := int64(nonLayoutBytes[40])
	if stepCount == 0 {
		stepCount = 256
	}

	layoutDataOffset := 44 + stepCount
	if _, err := romData.Seek(addr+layoutDataOffset, io.SeekStart); err != nil {
		return level{}, err
	}

	layout, bytesRead, err := DecompressData(romData)
	if err != nil {
		return level{}, err
	}

	return level{
		Size:      layoutDataOffset + bytesRead,
		Layout:    l.CalculateRangeLayout(sanitizeLayout(layout), int(entities[0].LayoutIdx), true),
		Entities:  entities,
		StepCount: int(stepCount * 2),
		Versus:    entities[1].Id == 1,
	}, nil
}

func (l *Levels) InitTable() error {
	if levelDataSize > 0 {
		levelDataSize = 0
	}

	romData := l.RomIO.GetByteReader()
	tableBytes := make([]byte, LVL_T_ENTRY_SIZE*LVL_T_ENTRY_COUNT)
	if _, err := romData.ReadAt(tableBytes, LVL_T_START_ADDR); err != nil {
		return fmt.Errorf("Failed to read table data: %v", err)
	}

	t := map[string]map[string]level{}

	for i := 0; i < len(tableBytes); i += 8 {
		room := tableBytes[i+5]
		roomText := fmt.Sprintf("%02x", room)
		// initialize nested map when new key is added
		if _, found := t[roomText]; !found {
			t[roomText] = map[string]level{}
		}

		entryAddr, err := strconv.ParseInt(fmt.Sprintf("%05x", int(LVL_T_START_ADDR)+i), 16, 64)
		if err != nil {
			return err
		}

		dataAddr, err := GetPhysicalAddr(tableBytes[i : i+4])
		if err != nil {
			return err
		}

		lvl, err := l.initLevel(dataAddr)
		lvl.TableAddr = entryAddr
		lvl.DataAddr = dataAddr
		lvl.TileSet = tableBytes[i+4]

		levelDataSize += lvl.Size
		t[roomText][fmt.Sprintf("%05x", lvl.TableAddr)] = lvl
	}
	l.Table = t

	return nil
}

func (l *Levels) UnsavedModifications() bool {
	for _, room := range RoomOrder {
		if currentRoom, found := l.Table[room]; found {
			levelKeys := l.GetLevelKeysByRoomKey(room)
			if len(levelKeys) == 0 {
				break
			}
			for _, levelKey := range levelKeys {
				if level, found := currentRoom[levelKey]; found {
					if level.Modified {
						return true
					}
				}
			}
		}
	}

	return false
}

func (l *Levels) GetLevelByKeys(roomKey, levelKey string) level {
	return l.Table[roomKey][levelKey]
}

func (l *Levels) GetLevelKeysByRoomKey(roomKey string) []string {
	roomKeys := slices.Collect(maps.Keys(l.Table[roomKey]))
	slices.Sort(roomKeys)
	return roomKeys
}

func (l *Levels) RecordModifications(modified level, roomKey, levelKey string) {
	l.Table[roomKey][levelKey] = modified
}

func longestRunFromIndex(stageData []byte, writeFrom int) runDetails {
	var longest runDetails
	for offset := 0; offset < writeFrom; offset++ {
		var run []byte
		var current runDetails

		for i := 0; i < len(stageData); i++ {
			if writeFrom+i >= len(stageData) {
				break
			}

			if stageData[i+offset] == stageData[writeFrom+i] {
				if len(run) == 0 {
					current.ReadStartIdx = i + offset
				}
				run = append(run, stageData[i+offset])

			} else {
				break
			}
		}
		if len(run) > 2 {
			if longest.Length < len(run) {
				longest.Length = len(run)
				longest.ReadStartIdx = current.ReadStartIdx
			}
		}
	}
	return longest
}

func cleanLayout(processed []int) []byte {
	clean := make([]byte, len(processed))
	for i, tile := range processed {
		switch tile {
		case 1:
			clean[i] = 0
		case 4:
			clean[i] = 3
		default:
			clean[i] = byte(tile)
		}
	}
	return clean
}

func (l *Levels) toBytes(data level) ([]byte, error) {
	// create entity table
	var entityBytes []byte
	for _, entity := range data.Entities {

		entityBytes = append(entityBytes, []byte{entity.Id, 0x00, entity.LayoutIdx % 7, entity.LayoutIdx / 7}...)
	}

	var stepCountByte byte
	stepCount := data.StepCount / 2
	if stepCount == 256 {
		stepCountByte = 0xFF
	} else {
		stepCountByte = byte(stepCount)
	}

	scBytes := []byte{stepCountByte, 0x00, 0x07, 0x08}
	scPadding := make([]byte, stepCountByte)
	for i := 0; i < len(scPadding); i++ {
		scPadding[i] = 0x06
	}
	scBytes = append(scBytes, scPadding...)

	// clean and compress layout
	cleaned := cleanLayout(data.Layout)
	compressed := l.CompressLayout(padLayout(cleaned))

	return append(entityBytes, append(scBytes, compressed...)...), nil
}

func (l *Levels) SaveToRom(lvl level, roomKey, levelKey string) {
	levelBytes, err := l.toBytes(lvl)
	if err != nil {
		displayError(err, "Failed to save to ROM")
		return
	}

	romData := l.RomIO.GetByteReader()

	// lvl.Size reflects the size before any modifications
	nextLvlAddr := lvl.DataAddr + lvl.Size
	nextLvlOffset := nextLvlAddr - 0xC0000
	remainingLevelBytes := make([]byte, levelDataSize-nextLvlOffset)
	_, err = romData.ReadAt(remainingLevelBytes, nextLvlAddr)
	if err != nil {
		displayError(err, "Failed to save to ROM")
		return
	}
	bytesToWrite := append(levelBytes, remainingLevelBytes...)

	delta := int64(len(levelBytes)) - lvl.Size
	unusedDataSize := LVL_D_MAX_SIZE - levelDataSize - delta
	if unusedDataSize < 0 {
		displayError(err, "Failed to save to ROM, no free space")
		return
	}

	unusedBytes := make([]byte, unusedDataSize)
	for i := 0; i < len(unusedBytes); i++ {
		unusedBytes[i] = 0xFF
	}

	// combine the write of the new level data and the trailing unmodified level data
	_, err = l.RomIO.WriteBytesAt(append(bytesToWrite, unusedBytes...), lvl.DataAddr)
	if err != nil {
		displayError(err, "Failed to save to ROM")
		return
	}

	levelDataSize += delta

	// update table entry
	lvl.Size += delta
	lvl.Modified = false
	l.RecordModifications(lvl, roomKey, levelKey)

	tableSize := LVL_T_END_ADDR - LVL_T_START_ADDR
	tableBytes := make([]byte, tableSize)
	_, err = romData.ReadAt(tableBytes, LVL_T_START_ADDR)
	if err != nil {
		displayError(err, "Failed to save to ROM")
		return
	}

	for i := 0; i < len(tableBytes); i += LVL_T_ENTRY_SIZE {

		entryAddr := fmt.Sprintf("%05x", int(LVL_T_START_ADDR)+i)
		roomKey := fmt.Sprintf("%02x", tableBytes[i+5])
		currentDataAddr, err := GetPhysicalAddr(tableBytes[i : i+4])
		if err != nil {
			displayError(err, "Failed to save to ROM")
			return
		}

		if currentDataAddr == lvl.DataAddr {
			tableBytes[i+4] = lvl.TileSet
			continue
		}

		if currentDataAddr > lvl.DataAddr {
			// segment shouldn't be updated since level data is from 0xC0000 to 0xCFFFF
			offset := binary.LittleEndian.Uint16(tableBytes[i : i+2])
			var convertedDelta uint16
			if delta >= 0 {
				convertedDelta = offset + uint16(delta)
			} else {
				convertedDelta = offset - uint16(delta*-1)
			}
			updatedDataAddr := make([]byte, 2)
			binary.LittleEndian.PutUint16(updatedDataAddr, convertedDelta)
			tableBytes[i] = updatedDataAddr[0]
			tableBytes[i+1] = updatedDataAddr[1]

			// update internal table
			if lvl, found := l.Table[roomKey][entryAddr]; found {
				lvl.DataAddr += delta
				l.Table[roomKey][entryAddr] = lvl
			}
		}
	}

	_, err = l.RomIO.WriteBytesAt(tableBytes, LVL_T_START_ADDR)
	if err != nil {
		displayError(err, "Failed to save to ROM")
		return
	}
}

func padLayout(layout []byte) []byte {
	var paddedLayout []byte
	for i := 0; i < len(layout); i += 7 {
		paddedLayout = append(paddedLayout, layout[i:i+7]...)
		paddedLayout = append(paddedLayout, rowPadding...)
	}
	return append(paddedLayout, endPadding...)
}

func (l *Levels) CompressLayout(layout []byte) []byte {

	var compressedStg []byte
	var asIs []byte

	for i := 0; i < len(layout); {
		run := longestRunFromIndex(layout, i)
		if run.Length == 0 {
			asIs = append(asIs, layout[i])
			i++
		} else {
			// flush bytes that are kept as is
			if len(asIs) > 0 {
				withPrefix := []byte{byte(len(asIs))}
				withPrefix = append(withPrefix, asIs...)
				compressedStg = append(compressedStg, withPrefix...)
				asIs = []byte{}
			}

			var command byte = 0x90
			if run.Length == 4 {
				command = 0xA0
			} else if run.Length == 5 {
				command = 0xB0
			} else if run.Length == 6 {
				command = 0xC0
			} else if run.Length == 7 {
				command = 0xD0
			} else if run.Length == 8 {
				command = 0xE0
			} else if run.Length == 9 {
				command = 0xF0
			} else if run.Length > 9 {
				command = 0x80
			}
			bytesToWriteCommandString := []byte{command, byte(i - run.ReadStartIdx)}
			if command == 0x80 {
				bytesToWriteCommandString = append(bytesToWriteCommandString, byte(run.Length-10))
			}
			compressedStg = append(compressedStg, bytesToWriteCommandString...)
			i += run.Length
		}
	}
	return append(compressedStg, 0x00)
}
