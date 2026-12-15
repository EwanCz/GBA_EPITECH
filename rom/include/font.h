
#include <stdbool.h>

#include "type.h"

typedef struct gba_font_s {
    const bool proportional;
    const char name[32];

    // ascii range
    const u8 ascii_s;
    const u8 ascii_e;

    // what could be consider the bottom of the line, some char like g/p can
    // cross it
    const u8 line_limit;

    // bitmap
    const u32 bitmap_size;
    const u8 *bitmap;

    // taille du caractère en x (unique if mono, custom is prop)
    const u8 *width;

    // taille d'un caractère en y (prop do not alter it them only one)
    const u8 height;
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
