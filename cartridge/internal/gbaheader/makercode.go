package gbaheader

import "errors"

type MakerCode struct {
	Code string
}

var Makers map[string]string = map[string]string{
	"01": "Nintendo",
	"69": "Electronic Arts",
}

func NewMC() MakerCode {
	code := "01"
	return MakerCode{Code: code}
}

func MakeMakerCode(code []byte) MakerCode {
	mc := MakerCode{Code: string(code)}

	return mc
}

func (m *MakerCode) ToBytes() []byte {
	return []byte(m.Code)
}

func (m *MakerCode) Set(maker string) error {
	code, err := mapRevLookup(Makers, maker)
	if err != nil {
		return err
	}
	m.Code = code

	return nil
}

func (m MakerCode) Print(depth int) {
	subDepth := depth + 1

	PrintHdrGroupName("maker_code", depth)

	PrintHdrString("code", m.Code, subDepth)
	PrintHdrString("maker", Makers[m.Code], subDepth)
}

func mapRevLookup[K comparable, V comparable](m map[K]V, value V) (K, error) {
	for key, v := range m {
		if v == value {
			return key, nil
		}
	}
	var zero K
	return zero, errors.New("value not found")
}
