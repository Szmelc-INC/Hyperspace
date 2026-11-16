{
  description = "Hyperspace: all-in-one Hyprland environment configs and tools";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAll (pkgs: rec {
        hyperspace = pkgs.stdenvNoCC.mkDerivation {
          pname = "hyperspace";
          version = "0.1.0";
          src = ./.;
          nativeBuildInputs = [ pkgs.makeWrapper pkgs.installShellFiles ];
          nativeCheckInputs = [ pkgs.python3 ];
          doCheck = true;
          dontBuild = true;
          checkPhase = ''
            patchShebangs bin tests
            tests/smoke.sh
          '';
          installPhase = ''
            runHook preInstall
            mkdir -p $out/share/hyperspace/bin $out/bin
            cp -r config assets $out/share/hyperspace/
            install -m755 bin/hyperspace bin/clip $out/share/hyperspace/bin/
            patchShebangs $out/share/hyperspace/bin
            makeWrapper $out/share/hyperspace/bin/hyperspace $out/bin/hyperspace \
              --set-default HYPERSPACE_ROOT $out/share/hyperspace \
              --prefix PATH : ${pkgs.lib.makeBinPath (with pkgs; [ coreutils diffutils findutils gnugrep gnused ])}
            installShellCompletion --bash --name hyperspace completions/hyperspace.bash
            installShellCompletion --zsh completions/_hyperspace
            installShellCompletion --fish completions/hyperspace.fish
            install -Dm644 README.md $out/share/doc/hyperspace/README.md
            install -Dm644 examples/config $out/share/doc/hyperspace/config.example
            install -Dm644 LICENSE $out/share/licenses/hyperspace/LICENSE
            runHook postInstall
          '';
          meta = with pkgs.lib; {
            description = "All-in-one Hyprland environment: configs and tools";
            homepage = "https://github.com/sernik77/hyperspace";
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
          packages = with pkgs; [ bash shellcheck gnumake python3 fish zsh ];
        };
      });
    };
}
