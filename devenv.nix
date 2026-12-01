{
  pkgs,
  config,
  ...
}:

let
  ocamlPackages = config.languages.ocaml.packages;
in
{
  packages = [
    pkgs.git
    ocamlPackages.csv
  ];

  languages.ocaml.enable = true;
}
