{
  description = "A basic flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-26.05";
  };

  outputs =
    { self, nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = nixpkgs.legacyPackages.${system};
    in
    {
      devShells.${system}.default = pkgs.mkShell {
        packages = with pkgs; [
          gcc-arm-embedded
        ];

        # ayyboy-advance (eframe/winit) dlopen's its Wayland/X11/OpenGL
        # backends at runtime, so they need to be on the library path.
        shellHook = ''
          export LD_LIBRARY_PATH="${
            pkgs.lib.makeLibraryPath (
              with pkgs;
              [
                wayland
                libxkbcommon
                libGL
                vulkan-loader
                libx11
                libxcursor
                libxi
                libxrandr
              ]
            )
          }:$LD_LIBRARY_PATH"
        '';
      };
    };
}
