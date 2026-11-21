package code

type MakerCode struct {
	Code  string
	Maker string
}

var makers map[string]string = map[string]string{
	"01": "Nintendo",
	"69": "Electronic Arts",
}

func MakeMakerCode(code []byte) MakerCode {
	mc := MakerCode{Code: string(code)}

	mc.Maker = makers[mc.Code]
	return mc

}
