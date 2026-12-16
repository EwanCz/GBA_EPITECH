const std = @import("std");

const def = @import("def");
const impl = @import("impl");

fn normalize(comptime T: type) type {
    return switch (@typeInfo(T)) {
        .pointer => |p| if (p.size == .c or p.size == .many and p.sentinel_ptr != null) {
            var attrs = p.attrs;

            attrs.@"allowzero" = false;

            return @Pointer(.many, attrs, p.child, null);
        } else T,
        else => T,
    };
}

fn compatible(comptime H: type, comptime I: type) bool {
    const hi = @typeInfo(H);
    const ii = @typeInfo(I);
    if (hi == .int and ii == .int)
        return hi.int.signedness == ii.int.signedness and ii.int.bits <= hi.int.bits;
    return normalize(H) == normalize(I);
}

fn sameSignature(comptime A: type, comptime B: type) bool {
    const a = @typeInfo(A).@"fn";
    const b = @typeInfo(B).@"fn";

    if (a.param_attrs.len != b.param_attrs.len) return false;
    if (!std.meta.eql(a.attrs.@"callconv", b.attrs.@"callconv")) return false;
    if (a.attrs.varargs != b.attrs.varargs) return false;

    const ra = a.return_type orelse return false;
    const rb = b.return_type orelse return false;
    if (normalize(ra) != normalize(rb)) return false;

    inline for (a.param_types, b.param_types) |ta, tb| {
        if (!compatible(ta.?, tb.?)) {
            @compileLog(ta.?);
            @compileLog(tb.?);
            return false;
        }
    }
    return true;
}

fn find_functions(comptime parent: type, name: [:0]const u8) bool {
    for (@typeInfo(parent).@"struct".decl_names) |elem_name| {
        const elem = @field(parent, elem_name);

        const typo = @typeInfo(@TypeOf(elem));

        switch (typo) {
            .type => {
                if (!find_functions(elem, name)) continue;
                return true;
            },
            .@"fn" => {},
            else => continue,
        }
        if (typo.@"fn".is_generic) {
            continue;
        }
        if (!@hasDecl(parent, name)) {
            continue;
        }
        const def_type = @TypeOf(@field(def, name));
        const parent_type = @TypeOf(@field(parent, name));
        if (!sameSignature(def_type, parent_type)) {
            @compileError("signature differs from header: " ++ name);
        }

        @export(&@field(parent, name), .{ .name = name });
        return true;
    }
    return false;
}

// Check and export every function declared in the header.
comptime {
    @setEvalBranchQuota(100_000);
    for (@typeInfo(def).@"struct".decl_names) |name| {
        // skip macros and built-ins unread: some cannot be evaluated
        if (!std.ascii.isLower(name[0])) continue;

        const info = @typeInfo(@TypeOf(@field(def, name)));

        // keep only real functions (macro functions are generic)
        if (info != .@"fn" or info.@"fn".is_generic) continue;

        if (!find_functions(impl, name)) {
            @compileError("missing implementation: " ++ name);
        }
    }
}
