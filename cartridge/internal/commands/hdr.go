package commands

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"

	"cartridge/internal/cli"
	"cartridge/internal/gbaheader"
)

func MakeHdr() (cli.Command, error) {
	hdr := cli.MakeCommand("hdr", "Header commands", []cli.Option{}, nil)

	gen, err := makeGen()
	if err != nil {
		return hdr, errors.New(err.Error() + " in Hdr")
	}

	subs := []cli.Command{
		makeDump(),
		gen,
	}

	for _, sub := range subs {
		if err := hdr.AddSub(sub); err != nil {
			return hdr, errors.New(err.Error() + " in Hdr")
		}
	}

	return hdr, nil

}

// ============================================================
// Dump
// ============================================================

func open_file(args []string) ([]byte, error) {
	if len(args) != 1 {
		return []byte{}, errors.New("dump take only one GBA_FILES as arguments")
	}
	file, err := os.ReadFile(args[0])

	if err != nil {
		return []byte{}, errors.New("failed to open: " + args[0])
	}
	return file, nil
}

func dump(options []cli.Option, args []string) error {
	file, err := open_file(args)
	if err != nil {
		return err
	}
	header := gbaheader.Header{}

	err = header.Make(file[:gbaheader.HeaderSize])
	if err != nil {
		return err
	}

	header.Print(0)
	return nil
}

func makeDump() cli.Command {
	cmd := cli.MakeCommand("dump", "dump / display cartridge header information", []cli.Option{}, dump)

	return cmd
}

// ============================================================
// Gen
// ============================================================

func getBinContent(options []cli.Option) ([]byte, error) {

	bin, err := cli.GetFirstOfOption("-b", options)
	if err != nil {
		return []byte{}, err
	}

	fileContent, err := os.ReadFile(bin)

	if err != nil {
		return []byte{}, errors.New("failed to open: " + bin)
	}
	return fileContent, nil

}

func setName(hd *gbaheader.Header, options []cli.Option, out string) error {
	op, err := cli.GetOption("-n", options)
	name := out
	if err == nil && op.Used {
		nb := len(op.Given)
		if nb != 1 {
			return errors.New("need 1 option but found " + strconv.Itoa(nb))
		}
		name = op.Given[0]
	}
	hd.SetName(name)
	return nil
}

func setGameCode(hd *gbaheader.Header, options []cli.Option, out string) {
	gc := gbaheader.NewGC()

	copy(gc.Abbrevation[:], out)

	if lang, err := cli.GetFirstOfOption("-l", options); err == nil {
		gc.SetLang(lang)
	}
	hd.SetGameCode(gc)
}

func setMakeCode(hd *gbaheader.Header, options []cli.Option) error {
	mc := gbaheader.NewMC()
	defer func() { hd.SetMakerCode(mc) }()

	code, err := cli.GetFirstOfOption("-m", options)
	if err != nil {
		return nil
	}
	return mc.Set(code)
}

func gen(options []cli.Option, args []string) error {
	hd := gbaheader.Header{}

	out, outErr := cli.GetFirstOfOption("-o", options)
	nameErr := setName(&hd, options, out)
	makeErr := setMakeCode(&hd, options)
	binContent, binErr := getBinContent(options)

	if err := errors.Join(outErr, nameErr, makeErr, binErr); err != nil {
		return err
	}
	setGameCode(&hd, options, out)

	err := os.WriteFile(out, append(hd.ToBytes(), binContent...), 0640)
	if err == nil {
		fmt.Print("Header Generated in " + out)
	}
	return err
}

func makeGen() (cli.Command, error) {

	bin, errBin := cli.MkOpt("binary", "input binary file [required]", cli.MkOptParam(true, "FILE"))
	out, errOut := cli.MkOpt("output", "ouput filename [required]", cli.MkOptParam(true, "FILE"))
	name, errName := cli.MkOpt("name", "internal cartridge name (default: filename)", cli.MkOptParam(true, "TEXT"))
	lang, errLang := cli.MkOpt("langage", "Game Language (default: Japan)", cli.MkOptParam(true, slices.Sorted(maps.Values(gbaheader.Languages))...))
	makers, errMakers := cli.MkOpt("makers", "Game makers (default: nintendo)", cli.MkOptParam(true, slices.Sorted(maps.Values(gbaheader.Makers))...))

	if err := errors.Join(errBin, errOut, errName, errLang, errMakers); err != nil {
		return cli.Command{}, fmt.Errorf("%w in Gen", err)
	}

	options := []cli.Option{
		bin,
		out,
		name,
		lang,
		makers,
	}

	cmd := cli.MakeCommand("gen", "header generation", options, gen)

	return cmd, nil
}
