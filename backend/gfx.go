package backend

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
)

const (
	BG_GFX_T_START_ADDR int64 = 0xF6D8F

	BG_GFX_T_ENTRY_SIZE  = 4
	BG_GFX_T_ENTRY_COUNT = 8

	TILE_DX = 8
	TILE_DY = 8

	SPRITE_SHADOW_START_ADDR int64 = 0x50100

	SPRITE_SHADOW_SIZE = 0x30

	SPRITE_GFX_T_START_ADDR int64 = 0xF6D73

	SPRITE_GFX_T_ENTRY_SIZE  = 4
	SPRITE_GFX_T_ENTRY_COUNT = 7

	SPRITE_UP       int64 = 0x0C
	SPRITE_RIGHT    int64 = 0x10
	SPRITE_DOWN     int64 = 0x14 // starting frame of the grounded animation cycle
	SPRITE_LEFT     int64 = 0x18
	SPRITE_SLEEPING int64 = 0x20

	SPRITE_SIZE_BYTES = 0x90
)

var (
	colorMap = []color.Color{
		color.Gray{0x00},
		color.Gray{0x22},
		color.Gray{0x44},
		color.Gray{0x66},
		color.Gray{0x99},
		color.Gray{0xBB},
		color.Gray{0xDD},
		color.Gray{0xFF},
	}
	bgPalette     = []color.Color{colorMap[0], colorMap[3], colorMap[5], colorMap[7]}
	spritePalette = []color.Color{color.Transparent, colorMap[3], colorMap[5], colorMap[7]}
)

// down, sleep, relativeToPc
var spriteStates = map[int][]int64{
	0: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_DOWN},
	1: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_DOWN},
	2: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_DOWN},
	3: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_LEFT},
	4: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_UP},
	5: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_RIGHT},
	6: {SPRITE_DOWN, SPRITE_SLEEPING, SPRITE_RIGHT},
}

type Gfx struct {
	RomIO    RomIO
	TileSets []TileSet
	Sprites  []Sprite
}

type TileSet struct {
	Background string
	Tiles      []string
}

type Sprite struct {
	Down         string
	Sleep        string
	RelativeToPc string
}

func bytesToTiles(data []byte, palette []color.Color) []image.Image {
	tile := image.NewRGBA(image.Rect(0, 0, TILE_DX, TILE_DY))
	var tiles []image.Image
	for i := 0; i < len(data); i += 2 {
		// append tile and reset
		if i != 0 && i%16 == 0 {
			tiles = append(tiles, tile)
			tile = image.NewRGBA(image.Rect(0, 0, TILE_DX, TILE_DY))
		}

		// get palette index value using bitwise or on each bit per bitplane
		for j := 0; j < TILE_DX; j++ {
			leastSig := data[i] >> (7 - j) & 1
			mostSig := data[i+1] >> (7 - j) & 1
			mostSig = mostSig << 1
			value := mostSig | leastSig

			tile.Set(j, (i%16)/2, palette[value])
		}
	}
	// append last tile and return
	return append(tiles, tile)
}

func (g *Gfx) GetTileSet(tileset int) TileSet {
	return g.TileSets[tileset]
}

func (g *Gfx) createTileSetAssets(tiles []image.Image) error {

	rows := len(tiles) / 16
	tileSet := image.NewGray(image.Rect(0, 0, 16*TILE_DX, rows*TILE_DY))

	for i := 0; i < rows; i++ {
		for j := 0; j < 16; j++ {
			tile := tiles[j+i*16]
			draw.Draw(tileSet, image.Rect(j*TILE_DX, i*TILE_DY, j*TILE_DX+TILE_DX, i*TILE_DY+TILE_DY), tile, image.Point{0, 0}, draw.Src)

		}
	}

	bg := image.NewGray(image.Rect(0, 0, 8*8*4, 8*8*3))
	for i := 0; i < 3; i++ {
		for j := 0; j < 4; j++ {
			draw.Draw(bg, image.Rect(j*64, i*64, j*64+64, i*64+64), tileSet, image.Point{8 * 8, 0}, draw.Src)
		}
	}

	bgScreenCrop := bg.SubImage(image.Rect(0, 48, 4*8*7, 48+9*2*8))

	buf := new(bytes.Buffer)
	if err := png.Encode(buf, bgScreenCrop); err != nil {
		return err
	}
	data := buf.Bytes()
	dst := make([]byte, base64.StdEncoding.EncodedLen(len(data)))
	base64.StdEncoding.Encode(dst, data)

	index := 0
	var t []string
	for i := 0; i < tileSet.Rect.Dy()/16; i++ {
		for j := 0; j < 2; j++ {
			sub := tileSet.SubImage(image.Rect(j*32, i*16, j*32+32, i*16+16))

			buf := new(bytes.Buffer)
			if err := png.Encode(buf, sub); err != nil {
				return err
			}
			data := buf.Bytes()
			dst := make([]byte, base64.StdEncoding.EncodedLen(len(data)))
			base64.StdEncoding.Encode(dst, data)
			t = append(t, string(dst))

			index++

		}
	}

	g.TileSets = append(g.TileSets, TileSet{Background: string(dst), Tiles: t})

	return nil
}

func (g *Gfx) InitGfx() error {
	// clear sprites (needed for dev)
	g.TileSets = []TileSet{}

	romData := g.RomIO.GetByteReader()
	gfxTableBytes := make([]byte, BG_GFX_T_ENTRY_COUNT*BG_GFX_T_ENTRY_SIZE)
	if _, err := romData.ReadAt(gfxTableBytes, BG_GFX_T_START_ADDR); err != nil {
		return err
	}

	for i := 0; i < len(gfxTableBytes); i += 4 {
		gfxDataAddr, err := GetPhysicalAddr(gfxTableBytes[i : i+4])
		if err != nil {
			return fmt.Errorf("Failed to init entry: %v", err)
		}

		if _, err := romData.Seek(gfxDataAddr, io.SeekStart); err != nil {
			return err
		}

		gfxData, _, err := DecompressData(romData)
		if err != nil {
			return err
		}

		if err := g.createTileSetAssets(bytesToTiles(gfxData, bgPalette)); err != nil {
			return err
		}
	}

	return nil
}

func (g *Gfx) InitSprites() error {
	// clear sprites (needed for dev)
	g.Sprites = []Sprite{}
	gameRom := g.RomIO.GetByteReader()

	shadowBytes := make([]byte, SPRITE_SHADOW_SIZE)
	if _, err := gameRom.ReadAt(shadowBytes, SPRITE_SHADOW_START_ADDR); err != nil {
		return err
	}
	tiles := bytesToTiles(shadowBytes, spritePalette)

	shadow := image.NewRGBA(image.Rect(0, 0, 24, 26))
	for i, tile := range tiles {
		draw.Draw(shadow, image.Rect(i*8, 18, i*8+8, 26), tile, image.Point{0, 0}, draw.Src)
	}

	spriteTableBytes := make([]byte, SPRITE_GFX_T_ENTRY_COUNT*SPRITE_GFX_T_ENTRY_SIZE)
	if _, err := gameRom.ReadAt(spriteTableBytes, SPRITE_GFX_T_START_ADDR); err != nil {
		return err
	}

	for i := 0; i < len(spriteTableBytes); i += SPRITE_GFX_T_ENTRY_SIZE {
		spriteDataAddr, err := GetPhysicalAddr(spriteTableBytes[i : i+4])
		if err != nil {
			return fmt.Errorf("Failed to init entry: %v", err)
		}

		var orientations []string
		for _, state := range spriteStates[i/SPRITE_GFX_T_ENTRY_SIZE] {
			spriteBytes := make([]byte, SPRITE_SIZE_BYTES)
			if _, err := gameRom.ReadAt(spriteBytes, spriteDataAddr+state*SPRITE_SIZE_BYTES); err != nil {
				return err
			}

			tiles := bytesToTiles(spriteBytes, spritePalette)
			sprite := image.NewRGBA(image.Rect(0, 0, 24, 26))
			draw.Draw(sprite, image.Rect(0, 0, 24, 26), shadow, image.Point{0, 0}, draw.Src)
			for i := 0; i < 3; i++ {
				for j := 0; j < 3; j++ {
					tile := tiles[j+i*3]

					draw.Draw(sprite, image.Rect(j*TILE_DX, i*TILE_DY, j*TILE_DX+TILE_DX, i*TILE_DY+TILE_DY), tile, image.Point{0, 0}, draw.Over)
				}
			}

			buf := new(bytes.Buffer)
			if err := png.Encode(buf, sprite); err != nil {
				return err
			}
			data := buf.Bytes()
			dst := make([]byte, base64.StdEncoding.EncodedLen(len(data)))
			base64.StdEncoding.Encode(dst, data)
			orientations = append(orientations, string(dst))
		}
		g.Sprites = append(g.Sprites, Sprite{
			Down:         orientations[0],
			Sleep:        orientations[1],
			RelativeToPc: orientations[2],
		})
	}

	return nil
}
