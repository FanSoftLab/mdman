# LICENSES

mdman has the [MIT license](LICENSE). Copyright © 2026 nikolya, © 2025 Fathan.

The table lists the main components inside the app. The license texts of everything inside the binary are in
[third_party/licenses.txt](third_party/licenses.txt). After a change in `go.mod`, run `scripts/licenses.sh`.

| Component | Version | Description | License | Link |
|---|---|---|---|---|
| MyGo | 1.0.0-beta.19 | Native windows, interface, editor, and Markdown | MIT | <https://github.com/egoist/mygo> |
| untie | 0.5.x | TeX formulas | MIT OR Apache-2.0 | <https://github.com/caelyreth/untie> |
| go-mermaid | 0.4.x | Mermaid diagrams | MIT | <https://github.com/zkrebbekx/go-mermaid> |
| STIX Two Math | — | Font of the formulas | OFL-1.1 | <https://github.com/stipub/stixfonts> |
| go-text/typesetting | — | Text shaping | Unlicense OR BSD-3-Clause | <https://github.com/go-text/typesetting> |
| Go | 1.27 | Language, standard library, `golang.org/x` modules | BSD-3-Clause | <https://go.dev> |
| Octicons | — | Icons | MIT | <https://github.com/primer/octicons> |
| Material Icons | — | Icons | Apache-2.0 | <https://github.com/google/material-design-icons> |
| Feather | — | Icons | MIT | <https://github.com/feathericons/feather> |
| Font Awesome Free | 7.x | Icons | CC BY 4.0 | <https://github.com/FortAwesome/Font-Awesome> |

## Notes

- The icons are SVG paths in the source code. Font Awesome Free icons are by [Fonticons, Inc.](https://fontawesome.com), CC BY 4.0, with changes to size and color only.
- On Linux, mdman loads GTK 4 (LGPL-2.1-or-later) of the system. It is not in the packages.
