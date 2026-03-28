{
  description = "tpool";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "tpool";
          version = self.shortRev or self.dirtyShortRev or "dev";
          src = ./.;
          vendorHash = "sha256-GmW9awkrFYyuj500yHLGWGVEIJ07uZfzJTk3l+mCH40=";
          subPackages = [ "cmd/tpool" "cmd/tpoold" ];
          meta = {
            mainProgram = "tpool";
          };
        };
      }
    );
}
