const std = @import("std");
const builder = std.Build;

const GBA_LIB = struct {
    def: *builder.Module,
    impl: *builder.Module,
    lib: *builder.Step.Compile,
};

fn addFont(b: *std.Build, gba: GBA_LIB) void {
    const font_path_name = "src/fonts";
    const io = b.graph.io;
    const alloc = b.allocator;

    b.dependOnDirectoryContents(b.path(font_path_name));

    const font_path = b.root.join(alloc, font_path_name) catch @panic("OOM");
    var dir = font_path.root_dir.handle.openDir(io, font_path.sub_path, .{
        .iterate = true,
    }) catch |err| std.debug.panic("cannot open {s}: {t}", .{ font_path_name, err });
    defer dir.close(io);

    var c_files: std.ArrayList([]const u8) = .empty;
    var zig_src: std.ArrayList(u8) = .empty;
    zig_src.appendSlice(alloc, "const c = @import(\"c\");\n\n") catch @panic("OOM");

    zig_src.appendSlice(alloc, b.fmt(
        "pub const font_type = c.gba_font_t;\n\n",
        .{},
    )) catch @panic("OOM");

    var it = dir.iterate();
    while (it.next(io) catch |err| std.debug.panic("listing {s}: {t}", .{ font_path_name, err })) |entry| {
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
        .root = b.path(font_path_name),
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

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});

    var gba = GBA_LIB{ .def = undefined, .impl = undefined, .lib = undefined };

    const header = b.addTranslateC(.{ .optimize = optimize, .link_libc = false, .target = target, .root_source_file = b.path("include/gba.h") });
    gba.def = header.createModule();

    // code implementation
    gba.impl = b.addModule("gba", .{
        .root_source_file = b.path("src/draw.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "c", .module = gba.def }},
    });
    addFont(b, gba);

    // lib creation for impl check
    gba.lib = b.addLibrary(.{
        .name = "gba_lib",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/api.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{
                .{ .name = "def", .module = gba.def },
                .{ .name = "impl", .module = gba.impl },
            },
        }),
        .linkage = .static,
    });

    b.installArtifact(gba.lib);
}
