/*
** EPITECH PROJECT, 2026
** screen
** File description:
** compute on screen
*/

#include "screen.h"

#include "type.h"

void dinit(void)
{
    volatile u16 *hw_lcd_dispcnt_addr =
        (void *)0x04000000;  // LCD Display Control

    // configure the LCD
    // - select mode 3 : full screen Video RAM
    // - select background 2 : required by the mode 3
    *hw_lcd_dispcnt_addr = 0x0403;
}

void dclear(u16 color)
{
    volatile u16 *hw_vram_addr = (void *)0x06000000;  // Video RAM

    for (u16 i = 0; i < SCREEN_X * SCREEN_Y; i++) {
        hw_vram_addr[i] = color;
    }
}

void drect(i16 x1, i16 y1, i16 x2, i16 y2, u16 color)
{
    volatile u16 *hw_vram_addr = (void *)0x06000000;  // Video RAM

    if (x1 > x2 || y1 > y2 || y2 > SCREEN_Y || x2 > SCREEN_X) {
        return;
    }

    for (i16 x = x1; x <= x2; x++) {
        for (i16 y = y1; y <= y2; y++) {
            hw_vram_addr[x * SCREEN_X + y] = color;
        }
    }
}

void dpixel(i16 x, i16 y, u16 color)
{
    volatile u16 *hw_vram_addr = (void *)0x06000000;  // Video RAM

    hw_vram_addr[x * SCREEN_X + y] = color;
}

i16 dgetpixel(i16 x, i16 y)
{
    volatile u16 *hw_vram_addr = (void *)0x06000000;  // Video RAM

    return hw_vram_addr[x * SCREEN_X + y];
}
