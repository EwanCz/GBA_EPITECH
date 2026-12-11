const std = @import("std");

const def = @import("def");
const impl = @import("impl");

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
        if (@TypeOf(@field(def, name)) != @TypeOf(@field(parent, name)))
            @compileError("signature differs from header: " ++ name);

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
