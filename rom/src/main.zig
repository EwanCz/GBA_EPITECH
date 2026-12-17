const gba = @import("gba");
const color = gba.color;
const print = gba.print;

export fn main() void {
    gba.screen.dinit();
    gba.screen.dclear(gba.color.red);

    print.dtext_opt(10, 100, color.black, color.green, print.HALIGN_TOP, print.VALIGN_LEFT, "Monospaced : iiiiiii");

    while (true) {}
}
