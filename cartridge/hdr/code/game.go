package code

import "cartridge/hdr/printer"

type GameCode struct {
	Code     string
	Date     string
	Language string
}

var dates map[byte]string = map[byte]string{
	'A': "2001..2003",
	'B': "2003",
	'F': "software emulated NES games",
	'K': "acceleration sensor",
	'P': "dot-code scanner",
	'R': "cartridge with rumble and z-axis gyro sensor",
	'U': "cartridge with RTC and solar sensor",
	'V': "cartridge with rumble",
}

var languages map[byte]string = map[byte]string{
	'J': "Japan",
	'P': "Europe/Elsewhere",
	'F': "French",
	'S': "Spanish",
	'E': "USA/English",
	'D': "German",
	'I': "Italian",
}

func MakeGameCode(code []byte) GameCode {
	gc := GameCode{Code: "", Date: ""}

	for _, value := range code {
		gc.Code += string(value)
	}
	gc.Date = dates[gc.Code[0]]
	gc.Language = languages[gc.Code[3]]

	return gc
}

func (g GameCode) Print(depth int) {
	subDepth := depth + 1

	printer.PrintHdrGroupName("game_code", depth)

	printer.PrintHdrString("code", g.Code, subDepth)
	printer.PrintHdrString("date", g.Date, subDepth)
	printer.PrintHdrString("language", g.Language, subDepth)
}
