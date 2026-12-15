package font

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func isRed(color color.Color) bool {
	r, g, b, _ := color.RGBA()
	return (r>>8) == 255 && (g>>8) == 0 && (b>>8) == 0
}
func isWhite(color color.Color) bool {
	r, g, b, _ := color.RGBA()
	return (r>>8) == 255 && (g>>8) == 255 && (b>>8) == 255
}
func isBlack(color color.Color) bool {
	r, g, b, _ := color.RGBA()
	return (r>>8) == 0 && (g>>8) == 0 && (b>>8) == 0
}
func isPurple(color color.Color) bool {
	r, g, b, _ := color.RGBA()
	return (r>>8) == 231 && (g>>8) == 0 && (b>>8) == 225
}
func isStartCharacter(img image.Image, pos [2]int) bool {
	if !isRed(img.At(pos[0], pos[1])) ||
		!isRed(img.At(pos[0]+1, pos[1])) ||
		!isRed(img.At(pos[0], pos[1]+1)) {
		return false
	}
	d_r, d_g, d_b, _ := img.At(pos[0]+1, pos[1]+1).RGBA()

	return (d_r>>8) == 0 && (d_g>>8) == 0 && (d_b>>8) == 0
}

func getCharLen(imgSize *image.Point, config FontConfig) ([2]int, error) {
	gs_x := config.GlyphSize[0]
	gs_y := config.GlyphSize[1]
	margin := config.GlyphPadding
	margin_pixel_x := (margin*gs_x + margin)
	margin_pixel_y := (margin*gs_y + margin)

	char_len := [2]int{(imgSize.X - margin_pixel_x) / gs_x, (imgSize.Y - margin_pixel_y) / gs_y}

	if char_len[1] < 5 || char_len[1] > 15 {
		return [2]int{}, errors.New("the y len of each char must be between 5 and 15")
	}

	if char_len[0] != 8 {
		return [2]int{}, fmt.Errorf("stored on 8 bit, y must be as well, got: %d", char_len[0])
	}

	return char_len, nil
}

func getLimit(img image.Image, padding int, charLen [2]int) (uint8, error) {
	x := padding
	for y := padding; y < charLen[1]+padding; y++ {
		if isPurple(img.At(x, y)) {
			return uint8(y - padding), nil
		}
	}

	return 0, errors.New("could not find the purple limit for the line limit")
}

func updateCharacterMargin(charMin *[2]int, charMax *[2]int, img image.Image) {
	x0, x1 := charMin[0], charMax[0]
	y0, y1 := charMin[1], charMax[1]

	rowHasInk := func(x int) bool {
		isBackground := func(c color.Color) bool {
			return isWhite(c) || isPurple(c)
		}

		for y := y0; y < y1; y++ {
			if !isBackground(img.At(x, y)) {
				return true
			}
		}
		return false
	}

	top := x0
	for top < x1 && !rowHasInk(top) {
		top++
	}
	if top == x1 { // nothing but background
		return
	}

	bottom := x1 - 1
	for bottom > top && !rowHasInk(bottom) {
		bottom--
	}

	charMin[0] = top
	charMax[0] = bottom + 1
}

func makeCharacterByte(prop bool, charMin [2]int, img image.Image, charLen [2]int) ([]uint8, uint8) {
	charMin[0] += 1
	charMin[1] += 1
	charMax := [2]int{charMin[0] + charLen[0], charMin[1] + charLen[1]}
	bytes := []uint8{}

	if prop {
		updateCharacterMargin(&charMin, &charMax, img)
	}
	for y := charMin[1]; y < charMax[1]; y++ {
		var hex uint8 = 0x000000
		i := 7

		for x := charMin[0]; x < charMax[0]; x++ {

			if isBlack(img.At(x, y)) {
				hex |= 1 << i
			} else {
				hex |= 0 << i
			}
			i--
		}
		bytes = append(bytes, hex)
	}
	return bytes, uint8(charMax[0]) - uint8(charMin[0])
}

func genBitMap(img image.Image, config FontConfig, cFile *CStructureConfig, charLen [2]int) error {

	for line := 0; line < config.GlyphSize[1]; line++ {
		charMin := [2]int{0, (line * charLen[1]) + (config.GlyphPadding * line)}
		for charac := 0; charac < config.GlyphSize[0]; charac++ {
			if isStartCharacter(img, charMin) {
				return fmt.Errorf("pos x : %d, y: %d is not start of character", charMin[0], charMin[1])
			}
			bytes, size := makeCharacterByte(config.Proportional, charMin, img, charLen)
			cFile.Bitmap = append(cFile.Bitmap, bytes...)
			cFile.Width = append(cFile.Width, size)
			charMin[0] += charLen[0] + config.GlyphPadding
		}
	}
	return nil
}

func ParseFileFont(config FontConfig, cFile *CStructureConfig) error {
	f, err := os.Open(config.Path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		return fmt.Errorf("%s: %w", config.Path, err)
	}
	maxSize := img.Bounds().Max
	charLen, err := getCharLen(&maxSize, config)
	if err != nil {
		return err
	}
	if err := genBitMap(img, config, cFile, charLen); err != nil {
		return err
	}
	limit, err := getLimit(img, config.GlyphPadding, charLen)
	if err != nil {
		return err
	}
	cFile.LineLimit = limit
	cFile.Height = uint8(charLen[1])
	return nil
}
