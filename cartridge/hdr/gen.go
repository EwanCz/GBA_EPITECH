package hdr

import (
	cmd "cartridge/command"
	"cartridge/hdr/code"
	"cartridge/utils"
	"errors"
	"fmt"
	"os"
	"strconv"
)

func getBinContent(options []cmd.Option) ([]byte, error) {

	bin, err := cmd.GetFirstOfOption("-b", options)
	if err != nil {
		return []byte{}, err
	}

	fileContent, err := os.ReadFile(bin)

	if err != nil {
		return []byte{}, errors.New("failed to open: " + bin)
	}
	return fileContent, nil

}

func setName(hd *Header, options []cmd.Option, out string) error {
	op, err := cmd.GetOption("-n", options)
	name := out
	if err == nil && op.Used {
		nb := len(op.Given)
		if nb != 1 {
			return errors.New("need 1 option but found " + strconv.Itoa(nb))
		}
		name = op.Given[0]
	}
	hd.setName(name)
	return nil
}

func setGameCode(hd *Header, options []cmd.Option, out string) {
	hd.game_code = code.NewGC()

	copy(hd.game_code.Abbrevation[:], out)

	lang, err := cmd.GetFirstOfOption("-l", options)
	if err != nil {
		return
	}
	hd.game_code.SetLang(lang)
}

func setMakeCode(hd *Header, options []cmd.Option) error {
	hd.maker_code = code.NewMC()

	code, err := cmd.GetFirstOfOption("-m", options)
	if err != nil {
		return nil
	}
	return hd.maker_code.Set(code)
}

func gen(options []cmd.Option, args []string) error {
	hd := Header{}

	out, outErr := cmd.GetFirstOfOption("-o", options)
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

func makeGen() (cmd.Command, error) {

	bin, errBin := cmd.MkOpt("binary", "input binary file [required]", cmd.MkOptParam(true, "FILE"))
	out, errOut := cmd.MkOpt("output", "ouput filename [required]", cmd.MkOptParam(true, "FILE"))
	name, errName := cmd.MkOpt("name", "internal cartridge name (default: filename)", cmd.MkOptParam(true, "TEXT"))
	lang, errLang := cmd.MkOpt("langage", "Game Language (default: Japan)", cmd.MkOptParam(true, utils.MapGetValues(code.Languages)...))
	makers, errMakers := cmd.MkOpt("makers", "Game makers (default: nintendo)", cmd.MkOptParam(true, utils.MapGetValues(code.Makers)...))

	if err := errors.Join(errBin, errOut, errName, errLang, errMakers); err != nil {
		return cmd.Command{}, fmt.Errorf("%w in Gen", err)
	}

	options := []cmd.Option{
		bin,
		out,
		name,
		lang,
		makers,
	}

	cmd := cmd.MakeCommand("gen", "header generation", options, gen)

	return cmd, nil
}
