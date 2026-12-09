{
  description = "A Go-based CLI to generate .dockerignore files, inspired by gibo.";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        # Use the current Go patch release until the pinned nixpkgs includes it.
        go = if pkgs.lib.versionAtLeast pkgs.go.version "1.27.5" then pkgs.go else
          pkgs.go.overrideAttrs {
            version = "1.27.5";
            src = pkgs.fetchurl {
              url = "https://go.dev/dl/go1.27.5.src.tar.gz";
              hash = "sha256-cri6xmlmaxpycG8HA7q/iTbzFhg6/UzcR5rbKlmzR3k=";
            };
          };
        releaseVersions = builtins.filter (match: match != null) (
          map (builtins.match "## [[]([0-9]+[.][0-9]+[.][0-9]+)[]].*")
            (pkgs.lib.splitString "\n" (builtins.readFile ./CHANGELOG.md))
        );
        version = builtins.head (builtins.head releaseVersions);
      in
      {
        packages.default =
          (pkgs.buildGoModule.override { inherit go; }) {
            pname = "dibo";
            inherit version;
            src = ./.;

            # Use the dependencies already committed in vendor/.
            vendorHash = null;
            nativeBuildInputs = [ pkgs.installShellFiles ];

            postInstall = pkgs.lib.optionalString (pkgs.stdenv.buildPlatform.canExecute pkgs.stdenv.hostPlatform) ''
              "$out/bin/dibo" completion bash > dibo.bash
              "$out/bin/dibo" completion zsh > dibo.zsh
              "$out/bin/dibo" completion fish > dibo.fish
              installShellCompletion --cmd dibo dibo.bash dibo.zsh dibo.fish
            '';

            ldflags = [
              "-s"
              "-w"
              "-X github.com/anton-fuji/dibo/cmd.version=${version}"
            ];

            meta = with pkgs.lib; {
              description = "A Go-based CLI to generate .dockerignore files, inspired by gibo.";
              homepage = "https://github.com/anton-fuji/dibo";
              license = licenses.mit;
              maintainers = [ "anton-fuji" ];
              platforms = platforms.all;
            };
          };

        devShells.default = pkgs.mkShell {
          buildInputs = [
            go
            pkgs.gopls
            pkgs.golangci-lint
            pkgs.just
          ];
          shellHook = ''
            export GOTOOLCHAIN=auto
          '';
        };
      }
    );
}
