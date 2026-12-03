
#include <stdbool.h>
#include <stdint.h>

#include "screen.h"

typedef uint16_t u16;
typedef uint32_t u32;

// static void dclear(void)
// {
//     volatile u16 *hw_lcd_dispcnt_addr =
//         (void *)0x04000000;                           // LCD Display Control
//     volatile u16 *hw_vram_addr = (void *)0x06000000;  // Video RAM
//     // configure the LCD
//     // - select mode 3 : full screen Video RAM
//     // - select background 2 : required by the mode 3
//     *hw_lcd_dispcnt_addr = 0x0403;
//     // set Video RAM to red (automaticaly displayed on-screen)
//     // - screen width : 240
//     // - screen height : 160
//     // - colors :
//     // - red : 0x001f (5 bits)
//     // - green : 0x03e0 (5 bits)
//     // - bleue : 0x7c00 (5 bits)
//     for (u16 i = 0; i < 240 * 160; i++) {
//         hw_vram_addr[i] = 0x001f;
//     }
// }

void main(u32 r15, u32 r14, u32 r13)
{
    (void)r15;
    (void)r14;
    (void)r13;
    dinit();
    drect(50, 50, 100, 100, C_BLUE);
    while (true) {
        ;
    }
}
