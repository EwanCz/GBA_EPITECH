const std = @import("std");
const builder = std.Build;

const GBA_LIB = struct {
    def: *builder.Module,
    impl: *builder.Module,
    lib: *builder.Step.Compile,
};

fn addFont(b: *std.Build, gba: GBA_LIB) void {
    const io = b.graph.io;
    const alloc = b.allocator;

    b.dependOnDirectoryContents(b.path("./lib/fonts/"));

    const font_path = b.root.join(alloc, "lib/fonts/") catch @panic("OOM");
    var dir = font_path.root_dir.handle.openDir(io, font_path.sub_path, .{
        .iterate = true,
    }) catch |err| std.debug.panic("cannot open lib/fonts: {t}", .{err});
    defer dir.close(io);

    var c_files: std.ArrayList([]const u8) = .empty;
    var zig_src: std.ArrayList(u8) = .empty;
    zig_src.appendSlice(alloc, "const c = @import(\"c\");\n\n") catch @panic("OOM");

    zig_src.appendSlice(alloc, b.fmt(
        "pub const font_type = c.gba_font_t;\n\n",
        .{},
    )) catch @panic("OOM");

    var it = dir.iterate();
    while (it.next(io) catch |err| std.debug.panic("listing lib/fonts: {t}", .{err})) |entry| {
        if (entry.kind != .file or !std.mem.endsWith(u8, entry.name, ".c")) continue;
        const stem = entry.name[0 .. entry.name.len - 2]; // "mono.c" -> "mono"

        c_files.append(alloc, b.graph.dupeString(entry.name)) catch @panic("OOM");
        zig_src.appendSlice(alloc, b.fmt(
            "extern const font_{s}: c.gba_font_t;\npub const {s} = &font_{s};\n",
            .{ stem, stem, stem },
        )) catch @panic("OOM");
    }

    gba.impl.addIncludePath(b.path("include"));
    gba.impl.addCSourceFiles(.{
        .root = b.path("lib/fonts"),
        .files = c_files.items,
        .flags = &.{"-std=c11"},
    });

    const wf = b.addWriteFiles();
    const fonts_mod = b.createModule(.{
        .root_source_file = wf.add("fonts.zig", zig_src.items),
        .imports = &.{.{ .name = "c", .module = gba.def }},
    });
    gba.impl.addImport("fonts", fonts_mod);
}

fn buildGBALib(target: builder.ResolvedTarget, optimize: std.builtin.Optimize, b: *std.Build) GBA_LIB {
    var gba = GBA_LIB{ .def = undefined, .impl = undefined, .lib = undefined };

    const header = b.addTranslateC(.{ .optimize = optimize, .link_libc = false, .target = target, .root_source_file = b.path("include/gba.h") });
    gba.def = header.createModule();

    // code implementation
    gba.impl = b.createModule(.{
        .root_source_file = b.path("lib/draw.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "c", .module = gba.def }},
    });
    addFont(b, gba);

    // lib creation for impl check
    gba.lib = b.addLibrary(.{
        .name = "draw",
        .root_module = b.createModule(.{
            .root_source_file = b.path("lib/api.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{
                .{ .name = "def", .module = gba.def },
                .{ .name = "impl", .module = gba.impl },
            },
        }),
    });

    b.installArtifact(gba.lib);

    return gba;
}

pub fn build(b: *std.Build) void {
    const target = b.resolveTargetQuery(.{
        .cpu_arch = .arm,
        .os_tag = .gba,
    });

    const optimize = b.standardOptimizeOption(.{
        .preferred_optimize_mode = .small,
    });

    const gba = buildGBALib(target, optimize, b);

    const opt_map = b.option(bool, "map", "generate a map file") orelse false;

    const exe = b.addExecutable(.{
        .name = "rom",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
            .unwind_tables = .none,
            .strip = false,
            .imports = &.{.{ .name = "gba", .module = gba.impl }},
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
    check.dependOn(&gba.lib.step);

    // test
    const t = b.addTest(.{ .root_module = gba.impl });
    const run_t = b.addRunArtifact(t);
    b.step("test", "run tests").dependOn(&run_t.step);
}
