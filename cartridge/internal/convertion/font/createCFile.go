package font

import (
	"fmt"
	"os"
	"strings"
)

const fontFolder string = "rom/lib/fonts/"

func genFontVar(prop bool, list []uint8, name string) string {
	if prop {
		hex := strings.ReplaceAll(fmt.Sprintf("% #x", list), " ", ", ")
		return fmt.Sprintf("const u8 %s[] = { %s };\n", name, hex)
	}
	hex := fmt.Sprintf("% #x", list[0])
	return fmt.Sprintf("const u8 %s =  %s;\n", name, hex)
}

func genCFile(cFile *CStructureConfig) string {
	var b strings.Builder

	bitmapName := cFile.Name + "_bitmap"
	widthsName := cFile.Name + "_width"

	b.WriteString("#include \"font.h\"\n\n")
	b.WriteString(genFontVar(true, cFile.Bitmap, bitmapName))
	b.WriteString(genFontVar(cFile.Proportional, cFile.Width, widthsName))

	fmt.Fprintf(&b, "\nconst gba_font_t %s = {\n", cFile.Name)
	fmt.Fprintf(&b, "\t.proportional = %t,\n", cFile.Proportional)
	fmt.Fprintf(&b, "\t.name = \"%s\",\n", cFile.Name)
	fmt.Fprintf(&b, "\t.ascii_s = %d,\n", cFile.Ascii[0])
	fmt.Fprintf(&b, "\t.ascii_e = %d,\n", cFile.Ascii[1])
	fmt.Fprintf(&b, "\t.line_limit = %d,\n", cFile.LineLimit)
	fmt.Fprintf(&b, "\t.bitmap_size = %d,\n", len(cFile.Bitmap))
	fmt.Fprintf(&b, "\t.bitmap = %s,\n", bitmapName)
	ref := ""
	if !cFile.Proportional {
		ref = "&"
	}
	fmt.Fprintf(&b, "\t.width = %s%s,\n", ref, widthsName)
	fmt.Fprintf(&b, "\t.height = % #x,\n", cFile.Height)
	b.WriteString("};\n")

	return b.String()
}

func CreateCFile(filename string, cFile *CStructureConfig) error {
	path := fontFolder + filename
	return os.WriteFile(path, []byte(genCFile(cFile)), 0o644)
}
