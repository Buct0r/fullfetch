{
  description = "A neofetch/fastfetch-inspired CLI system info tool";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "i686-linux"
        "armv7l-linux"
      ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.buildGoModule {
            pname = "fullfetch";
            version = "3.1.0";
            src = self;

            vendorHash = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=";

            CGO_ENABLED = 0;

            ldflags = [
              "-s"
              "-w"
            ];

            meta = {
              description = "A neofetch/fastfetch-inspired CLI system info tool";
              homepage = "https://github.com/Buct0r/fullfetch";
              license = pkgs.lib.licenses.mit;
              mainProgram = "fullfetch";
            };
          };
        }
      );
    };
}
