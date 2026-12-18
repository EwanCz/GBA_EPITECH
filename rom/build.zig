const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.resolveTargetQuery(.{
        .cpu_arch = .arm,
        .os_tag = .gba,
    });

    const optimize = b.standardOptimizeOption(.{
        .preferred_optimize_mode = .small,
    });

    const gba_dep = b.dependency("romLib", .{ .target = target, .optimize = optimize });
    const gba_mod = gba_dep.module("gba");

    const opt_map = b.option(bool, "map", "generate a map file") orelse false;

    const exe = b.addExecutable(.{
        .name = "rom",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
            .unwind_tables = .none,
            .strip = false,
            .imports = &.{.{ .name = "gba", .module = gba_mod }},
        }),
    });

    // Link zig to linker and bootstrap
    exe.entry = .{ .symbol_name = "_bootstrap" };
    exe.root_module.addAssemblyFile(b.path("bootstrap.S"));
    exe.setLinkerScript(b.path("gba.ld"));
    exe.link_gc_sections = true;

    // make bin file
    const rom = exe.addObjCopy(.{ .format = .binary });
    const install_rom = b.addInstallBinFile(rom.getOutput(), "game.bin");
    b.getInstallStep().dependOn(&install_rom.step);
    // make map file
    if (opt_map) {
        const map = b.addSystemCommand(&.{ "arm-none-eabi-objdump", "-h", "-t", "-C" });
        map.addArtifactArg(exe);
        const install_map = b.addInstallBinFile(map.captureStdOut(.{}), "game.map");
        b.getInstallStep().dependOn(&install_map.step);
    }

    // check build
    const check = b.step("check", "Check if foo compiles");
    check.dependOn(&exe.step);
    // check.dependOn(&gba_dep.builder.step("step", ""));
}
