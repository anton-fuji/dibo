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
      in
      {
        packages.default =
          let
            version = "0.2.0";
          in
          pkgs.buildGoModule {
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

            preBuild = ''
              export GOTOOLCHAIN=auto
            '';

            preConfigure = ''
              export GOTOOLCHAIN=auto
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
          buildInputs = with pkgs; [
            go
            gopls
            golangci-lint
            just
          ];
          shellHook = ''
            export GOTOOLCHAIN=auto
          '';
        };
      }
    );
}
