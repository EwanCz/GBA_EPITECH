const gba = @import("gba");

export fn main() void {
    gba.screen.dinit();
    gba.screen.dclear(gba.color.red);

    while (true) {}
}
