const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.resolveTargetQuery(.{
        .cpu_arch = .arm,
        .os_tag = .gba,
    });

    const optimize = b.standardOptimizeOption(.{
        .preferred_optimize_mode = .small,
    });

    const header = b.addTranslateC(.{ .optimize = optimize, .link_libc = false, .target = target, .root_source_file = b.path("include/gba.h") });
    const gba_def = header.createModule();

    // code implementation
    const gba_impl = b.createModule(.{
        .root_source_file = b.path("lib/draw.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "c", .module = gba_def }},
    });

    // lib creation for impl check
    const lib = b.addLibrary(.{
        .name = "draw",
        .root_module = b.createModule(.{
            .root_source_file = b.path("lib/api.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{
                .{ .name = "def", .module = gba_def },
                .{ .name = "impl", .module = gba_impl },
            },
        }),
    });

    b.installArtifact(lib);

    const exe = b.addExecutable(.{
        .name = "rom",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
            .unwind_tables = .none,
            .strip = false,
            .imports = &.{.{ .name = "gba", .module = gba_impl }},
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
    const map = b.addSystemCommand(&.{ "arm-none-eabi-objdump", "-h", "-t", "-C" });
    map.addArtifactArg(exe);
    const install_map = b.addInstallBinFile(map.captureStdOut(.{}), "game.map");
    b.getInstallStep().dependOn(&install_map.step);

    // check build
    const check = b.step("check", "Check if foo compiles");
    check.dependOn(&exe.step);
    check.dependOn(&lib.step);
}
