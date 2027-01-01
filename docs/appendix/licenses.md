# Licenses

## Scope
Licenses of mdman and of the components inside it. mdman has the MIT license (see [LICENSE](../../LICENSE)).

## Components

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

## License Texts
The file [third_party/licenses.txt](../../third_party/licenses.txt) has the full license texts of all Go modules, fonts, and icons inside the binary.
In the app, open **Help** → **Licenses** → **Full license texts**.

To update the file after a change in `go.mod`, run:

```bash
scripts/licenses.sh
```

`go test` fails when the file does not match the dependencies.

## Notes
- The icons are SVG paths in the source code. Font Awesome Free icons are by [Fonticons, Inc.](https://fontawesome.com), CC BY 4.0, with changes to size and color only.
- On Linux, mdman loads GTK 4 (LGPL-2.1-or-later) of the system. It is not in the packages.

## Related Topics
- [Help Panel](../concepts/help-panel.md)
- [README](../../README.md)
