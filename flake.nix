{
  description = "Hyperspace: all-in-one Hyprland environment with a TUI/CLI manager";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      # version: the `var Version = "x.y.z"` line of internal/core/env.go
      versionLine = builtins.head (builtins.filter (l: builtins.match ''var Version = ".*"'' l != null)
        (nixpkgs.lib.splitString "\n" (builtins.readFile ./internal/core/env.go)));
      version = builtins.head (builtins.match ''var Version = "(.*)"'' versionLine);
    in
    {
      packages = forAll (pkgs: rec {
        hyperspace = pkgs.buildGoModule {
          pname = "hyperspace";
          inherit version;
          src = ./.;
          # Recompute after changing go.mod/go.sum: `make vendor-hash` (no nix needed).
          vendorHash = "sha256-zVORv7B9bF6KNGwOXZYsSZ7DFktP5TBa7nra936IIIU=";
          subPackages = [ "cmd/hyperspace" ];
          env.CGO_ENABLED = 0;
          ldflags = [ "-s" "-w" "-X main.version=${version}" ];

          nativeBuildInputs = [ pkgs.installShellFiles pkgs.makeWrapper ];
          nativeCheckInputs = [ pkgs.lua ];
          checkPhase = ''
            runHook preCheck
            go test ./...
            lua tests/hlmock.lua tests/legacy-hyprland.lua > legacy.calls
            lua tests/hlmock.lua config/hypr/hyprland.lua > modular.calls
            diff -u legacy.calls modular.calls
            runHook postCheck
          '';

          postInstall = ''
            share=$out/share/hyperspace
            mkdir -p $share/bin
            cp -r config assets $share/
            install -m755 bin/clip $share/bin/
            patchShebangs $share/bin
            wrapProgram $out/bin/hyperspace \
              --set-default HYPERSPACE_ROOT $share \
              --prefix PATH : ${pkgs.lib.makeBinPath (with pkgs; [ diffutils gnutar procps ])}
            installShellCompletion --cmd hyperspace \
              --bash <($out/bin/hyperspace completion bash) \
              --zsh  <($out/bin/hyperspace completion zsh) \
              --fish <($out/bin/hyperspace completion fish)
            install -Dm644 README.md LLM.md -t $out/share/doc/hyperspace
            install -Dm644 examples/config $out/share/doc/hyperspace/config.example
            install -Dm644 LICENSE -t $out/share/licenses/hyperspace
          '';

          meta = with pkgs.lib; {
            description = "All-in-one Hyprland environment: modular Lua config with a TUI/CLI manager";
            homepage = "https://github.com/Szmelc-INC/Hyperspace";
            license = licenses.mit;
            platforms = platforms.linux;
            mainProgram = "hyperspace";
          };
        };
        default = hyperspace;
      });

      apps = forAll (pkgs: rec {
        hyperspace = {
          type = "app";
          program = "${self.packages.${pkgs.system}.hyperspace}/bin/hyperspace";
        };
        default = hyperspace;
      });

      devShells = forAll (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools shellcheck gnumake python3 lua fish zsh ];
        };
      });
    };
}
