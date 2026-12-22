# LICENSES

mdman has the [MIT license](LICENSE). It is a port of [SvelteMark](https://github.com/MasFana/sveltemark) by Fathan (MIT).

The table lists the main components inside the app. The license texts of everything inside the binary are in
[third-party-licenses.txt](frontend/static/third-party-licenses.txt). After a change in `go.mod` or the npm packages, run `./build.sh licenses`.

| Component | Version | Description | License | Link |
|---|---|---|---|---|
| SvelteMark | upstream | Local Markdown editor that mdman is a port of | MIT | <https://github.com/MasFana/sveltemark> |
| Wails | 2.x | Desktop apps with Go and web technologies | MIT | <https://github.com/wailsapp/wails> |
| Svelte | 5.x | UI framework | MIT | <https://github.com/sveltejs/svelte> |
| CodeMirror | 6.x | Code editor for the browser | MIT | <https://github.com/codemirror/dev> |
| Mermaid | 11.x | Diagrams from text | MIT | <https://github.com/mermaid-js/mermaid> |
| KaTeX | 0.16.x | Math typesetting | MIT | <https://github.com/KaTeX/KaTeX> |
| highlight.js | 11.x | Syntax highlighting for code blocks | BSD-3-Clause | <https://github.com/highlightjs/highlight.js> |
| DOMPurify | 3.x | HTML sanitizer | MPL-2.0 OR Apache-2.0 | <https://github.com/cure53/DOMPurify> |
| Dexie.js | 4.x | IndexedDB wrapper | Apache-2.0 | <https://github.com/dexie/Dexie.js> |
| github-markdown-css | 5.x | GitHub Markdown styles | MIT | <https://github.com/sindresorhus/github-markdown-css> |
| github-slugger | 2.x | Heading ids | ISC | <https://github.com/Flet/github-slugger> |
| unified | 11.x | Markdown pipeline | MIT | <https://github.com/unifiedjs/unified> |
| remark | 11.x | Markdown parser (remark-parse) | MIT | <https://github.com/remarkjs/remark> |
| remark-rehype | 11.x | Markdown to HTML transformation | MIT | <https://github.com/remarkjs/remark-rehype> |
| remark-gfm | 4.x | GitHub Flavored Markdown support | MIT | <https://github.com/remarkjs/remark-gfm> |
| remark-math, rehype-katex | 6.x, 7.x | Math support | MIT | <https://github.com/remarkjs/remark-math> |
| rehype | 10.x | HTML output (rehype-stringify) | MIT | <https://github.com/rehypejs/rehype> |
| rehype-highlight | 7.x | Syntax highlighting in the pipeline | MIT | <https://github.com/rehypejs/rehype-highlight> |
| unist-util-visit | 5.x | Syntax tree traversal | MIT | <https://github.com/syntax-tree/unist-util-visit> |
| Octicons | — | Icons | MIT | <https://github.com/primer/octicons> |
| Material Icons | — | Icons | Apache-2.0 | <https://github.com/google/material-design-icons> |
| Feather | — | Icons | MIT | <https://github.com/feathericons/feather> |
| Font Awesome Free | 7.x | Icons | CC BY 4.0 | <https://github.com/FortAwesome/Font-Awesome> |

## Notes

- mdman uses DOMPurify under Apache-2.0.
- The icons are SVG paths in the source code. Font Awesome Free icons are by [Fonticons, Inc.](https://fontawesome.com), CC BY 4.0, with changes to size and color only.
- The build tools Vite (MIT), TypeScript (Apache-2.0) and svelte-check (MIT) are not in the app.
- The Linux AppImage also contains WebKitGTK and its libraries from Debian (LGPL and others). Inside it, `usr/share/doc` has their copyright files and `SOURCES.txt` with links to the source code, and `usr/share/common-licenses` has the license texts.
