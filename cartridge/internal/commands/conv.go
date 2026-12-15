package commands

import (
	"cartridge/internal/cli"
	"cartridge/internal/convertion/font"
	"errors"
	"fmt"
)

func conv(options []cli.Option, args []string) error {
	fmt.Println(args)
	if len(args) != 1 {
		return errors.New("conv take only one ASSET_PATH as arguments")
	}
	output, err := cli.GetFirstOfOption("-o", options)
	if err != nil {
		return err
	}
	fonts, err := font.GetsFromToml(args[0])
	if err != nil {
		return err
	}
	for name, fontConfig := range fonts.Font {
		cFile := font.CStructureConfig{Name: name, Proportional: fontConfig.Proportional,
			Ascii:  fontConfig.Ascii,
			Bitmap: []uint8{},
			Width:  []uint8{},
			Height: 0x00,
		}
		fmt.Println(fontConfig.Path)
		if err := font.ParseFileFont(fontConfig, &cFile); err != nil {
			return err
		}

		fmt.Println("after")
		if err := font.CreateCFile(output, &cFile); err != nil {
			return err
		}
	}
	return nil
}

func MakeConv() (cli.Command, error) {
	output, outErr := cli.MkOpt("output", "generated C file [required]", cli.MkOptParam(true, "PATH"))

	if err := errors.Join(outErr); err != nil {
		return cli.Command{}, fmt.Errorf("%w in Conv", err)
	}

	options := []cli.Option{
		output,
	}

	return cli.MakeCommand("conv", convDescription, options, conv), nil
}

const convDescription = `Convert a fonts asset into raw C files. Need a ASSET_PATH as parameter

    ASSET_PATH is a TOML file, one [font.<name>] table per font
    (<name> is used as the C symbol and the generated file name):

        [font.<name>]
        path          = "./font.png"  # string, spritesheet image (PNG)
        glyph_size    = [8, 12]       # [width, height] of one glyph, in pixels
        glyph_padding = 1             # int, pixels between glyphs on the sheet
        proportional  = true          # bool, true: per-glyph width/height tables
        ascii         = [32, 255]     # [first, last] ASCII code on the sheet
        line_height   = 12            # int, optional

    Unknown keys are rejected.`
