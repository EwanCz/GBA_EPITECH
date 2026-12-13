
#include <stdbool.h>

#include "type.h"

typedef struct gba_font_s {
    const bool proportional;
    const char name[32];

    // ascii range
    const u8 ascii_s;
    const u8 ascii_e;

    // bitmap
    const u32 bitmap_size;
    const u8 *bitmap;

    // monospace is ptr to one, prop is ptr to many
    const u8 *width;   // taille du caractère en x
    const u8 *height;  // taille du caractère en y

} gba_font_t;

/* exemple with mono

const u8 mono_bitmap[] = {0x00};
const u8 mono_width = 0x00;
const u8 mono_height = 0x00;

const gba_font_t mono = {
    .proportional = false,
    .name = "hello mono",

    .ascii_s = 32,
    .ascii_e = 255,

    .bitmap_size = 123,
    .bitmap = mono_bitmap,

    .width = &mono_width,
    .height = &mono_height,
};

*/
