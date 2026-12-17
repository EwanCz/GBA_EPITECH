
#include "screen.h"
/* Alignment settings for dtext_opt() and dprint_opt(). Combining a vertical
 and a horizontal alignment option specifies where a given point (x,y) should
 be relative to the rendered string. */
enum {
    /* Horizontal settings: default in dtext() is DTEXT_LEFT */
    DTEXT_VALIGN_LEFT = 0,
    DTEXT_VALIGN_CENTER = 1,
    DTEXT_VALIGN_RIGHT = 2,
    /* Vertical settings: default in dtext() is DTEXT_TOP */
    DTEXT_HALIGN_TOP = 0,
    DTEXT_HALIGN_MIDDLE = 1,
    DTEXT_HALIGN_BOTTOM = 2,
};
/* dtext_opt(): Display a string of text
 This function is the core of the text rendering interface */
extern void dtext_opt(
    u16 x, u16 y,            // Coordinates of the anchor of the rendered string
    color_t fg, color_t bg,  // Text color and background color
    u16 halign,      // Where x should be relative to the rendered string
    u16 valign,      // Where y should be relative to the rendered string
    char const *str  // String to display
);
/* dtext(): Simple version of dtext_opt() with defaults
 Calls dtext_opt() with bg=C_NONE, valign=DTEXT_LEFT and halign=DTEXT_TOP. */
extern void dtext(u16 x, u16 y, color_t fg, char const *text);
/* dprint_opt(): Display a formatted string
 This function is exactly like dtext_opt(), but accepts printf-like formats with
 arguments. */
extern void dprint_opt(
    u16 x, u16 y,            // Coordinates of the anchor of the rendered string
    color_t fg, color_t bg,  // Text color and background color
    u16 halign,          // Where x should be relative to the rendered string
    u16 valign,          // Where y should be relative to the rendered string
    char const *format,  // Printf-like format string to display
    ...                  // Potential variadic arguments
);
/* dprint(): Simple version of dprint_op() with defaults
Calls dprint_opt() with
 * bg=C_NONE, halign=DTEXT_LEFT and valign=DTEXT_TOP */
extern void dprint(u16 x, u16 y, u16 fg, char const *format, ...);
/* dtext_size(): Get the width and height of rendered text
 This function computes the size that the given string would take up if
 rendered */
extern void dtext_size(u16 *width,      // Rendered width
                       u16 *height,     // Rendered height
                       char const *str  // String to display
);
/* dprint_size(): Get the width and height of rendered formatted string
 This function is exactly like dtext_size(), but accepts printf-like formats
 with arguments. */
extern void dprint_size(
    u16 *width,          // Rendered width
    u16 *height,         // Rendered height
    char const *format,  // Printf-like format string to display
    ...                  // Potential variadic arguments
);
