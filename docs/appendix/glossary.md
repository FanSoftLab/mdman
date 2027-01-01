# Glossary

**Source of truth:** `locales/en.json` (UI strings) and `locales/uk.json` (Ukrainian translations)

## Terms

| Preferred Term | Definition | Context | Disallowed Variants | Ukrainian |
|---|---|---|---|---|
| app theme | The color scheme of the application window and UI chrome. Values: `dark`, `light`, `system`. | Settings, toolbar | application theme, UI theme | тема програми |
| auto-hide UI | A mode that hides the sidebar and toolbar until the pointer nears the window edge. | Settings, toolbar | zen mode, distraction-free mode | автоматично ховати панелі |
| blockquote | A Markdown block element for quoted text, rendered with a left border. | Toolbar, context menu | quote, citation | цитата |
| code block | A fenced Markdown block for multi-line code with syntax highlighting. | Toolbar, context menu | fenced code, code fence | блок коду |
| context menu | Right-click menu in the editor showing formatting and editing actions. | Editor | right-click menu | контекстне меню |
| diagram | A visual chart rendered from Mermaid syntax in a code block. | Toolbar, preview | Mermaid chart, graph | діаграма |
| editor | The pane where you write Markdown. | UI layout, settings | editing pane, markdown editor | редактор |
| folder | A directory in the workspace that contains notes or other folders. | Explorer, file tree | directory, dir | тека |
| GFM | GitHub Flavored Markdown — the Markdown dialect mdman supports (tables, task lists, strikethrough, autolinks). | Concept, reference | GitHub Markdown | GFM |
| heading | A Markdown heading level 1–6 (`#` to `######`). | Toolbar, context menu | header, title | заголовок |
| help panel | The in-app documentation dialog with overview, shortcuts, Markdown examples, about, and licenses. | Toolbar, shortcut `F1` | help dialog, documentation | довідка |
| horizontal rule | A thematic break in Markdown (`---`). | Toolbar, context menu | divider, line | горизонтальна лінія |
| inline code | Monospaced text within a line, wrapped in backticks (`` `code` ``). | Toolbar, context menu | code span | вбудований код |
| TeX | The syntax of formulas. mdman draws them in the preview. | Concept, toolbar | LaTeX renderer, KaTeX | TeX |
| keyboard shortcut | A key combination that triggers an action (e.g., `Ctrl+S` to save). | Help panel, toolbar tooltips | hotkey, key binding | гаряча клавіша |
| language | The UI language. Values: `en` (English), `uk` (Ukrainian). | Settings | locale, UI language | мова |
| link | A Markdown hyperlink (`[text](url)`). | Toolbar, context menu | hyperlink | посилання |
| math block | A display math formula wrapped in `$$...$$`. | Toolbar, context menu | display math, formula block | блок формул |
| Mermaid | A diagramming tool that renders charts from text definitions in fenced code blocks. | Concept, toolbar | diagram tool | Mermaid |
| note | A single Markdown file (`.md`, `.markdown`, `.mdown`, `.txt`) edited in mdman. | User-facing: "Create a note", "Open a note" | file, document, markdown file | файл |
| preview | The pane that shows the formatted document. | UI layout, settings | preview pane, rendered view | перегляд |
| preview theme | The color scheme of the preview. Values: `dark`, `light`, `system`. | Settings | document theme | тема перегляду |
| recent files | A list of recently opened notes, persisted across sessions. | Sidebar panel, help | history, recent | останні файли |
| sidebar | The left panel with the file tree. | UI layout, toolbar | explorer, file explorer | бічна панель |
| strikethrough | Text with a line through it (`~~text~~`). | Toolbar, context menu | strikeout, crossed out | закреслений |
| tab | An editor tab holding one open note. | Tab bar, shortcuts | editor tab | вкладка |
| table | Cells in rows and columns. Tables with merged cells are HTML. | Toolbar, context menu | markdown table | таблиця |
| table editor | The window with a grid that makes and changes tables. | Toolbar, context menu | table dialog, table tool | редактор таблиць |
| table of contents (TOC) | A navigable list of headings extracted from the current note. | Toolbar, right panel | TOC, outline | зміст |
| task list | A Markdown list with checkboxes (`- [ ]`, `- [x]`). | Toolbar, context menu | checklist, todo list | список завдань |
| toolbar | The row of formatting buttons below the tabs. It shows only while the text shows. | UI layout | formatting bar, action bar | панель інструментів |
| view-only mode | The view **Preview**: the document without the editor. | Toolbar | read-only mode, preview mode | режим перегляду |
| workspace | The root folder opened in the sidebar; all notes live inside it. | Explorer, settings | root folder, project folder | робоча тека |

## Abbreviations

| Abbreviation | Full Form | First-Use Context |
|---|---|---|
| TOC | Table of Contents | "The table of contents (TOC) lists headings..." |
| GFM | GitHub Flavored Markdown | "mdman supports GitHub Flavored Markdown (GFM)..." |
| JSON | JavaScript Object Notation | "Settings are stored in a JSON (JavaScript Object Notation) file..." |
| CLI | Command-Line Interface | "The build script provides a CLI (command-line interface)..." |
| GPU | Graphics Processing Unit | "On Linux, the driver of the GPU can cause a black window..." |
| UI | User Interface | "The UI (user interface) consists of..." |
| HTML | HyperText Markup Language | "The preview draws a safe part of HTML..." |
| SVG | Scalable Vector Graphics | "Icons are inline SVG (Scalable Vector Graphics)..." |
| URL | Uniform Resource Locator | "Enter the link URL (Uniform Resource Locator)..." |

## UI Strings

`locales/en.json` is the single source of the user-facing text. Quote UI labels from it exactly.

## Usage Rules

1. **Use preferred terms exactly** — match spelling, capitalization, and spacing from this table.
2. **Do not substitute disallowed variants** — e.g., never write "directory" when "folder" is the user-facing term.
3. **Define abbreviations at first use** in each topic — then use the abbreviation alone.
4. **UI labels in docs** must match `locales/en.json` exactly (including capitalization).
5. **Code identifiers** in docs use exact casing from source (`themeApp`, not "Theme App").
6. **Ukrainian terms** in `locales/uk.json` must stay in sync — any new English term requires a Ukrainian entry.
