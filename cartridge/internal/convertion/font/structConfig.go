package font

type CStructureConfig struct {
	Proportional bool
	Name         string
	Ascii        [2]uint8
	LineLimit    uint8
	Bitmap       []uint8
	Width        []uint8
	Height       uint8
}
