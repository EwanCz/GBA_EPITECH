package gbaheader

var TitleSize int = 12

type GameTitle struct {
	Value string
}

func MakeGameTitle(title []byte) GameTitle {
	return GameTitle{Value: string(title)}
}

func (t *GameTitle) Print(depth int) {
	PrintHdrString("game_title", t.Value, depth)
}

func (t *GameTitle) Gen() []byte {
	bytes := make([]byte, TitleSize)
	valSize := len(t.Value)
	i := 0

	for ; i < TitleSize && i < valSize; i++ {
		bytes[i] = t.Value[i]
	}

	for ; i < TitleSize; i++ {
		bytes[i] = 0x00
	}

	return bytes

}
