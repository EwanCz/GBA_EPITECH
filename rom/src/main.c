
#include <stdbool.h>
#include <stdint.h>

#include "screen.h"

typedef uint16_t u16;
typedef uint32_t u32;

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
