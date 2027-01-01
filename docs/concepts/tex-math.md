# TeX Math

## Purpose
Write formulas in **notes** with the syntax of TeX and see them in the **preview**.

## What It Is
mdman draws formulas itself with the Go library [untie](https://github.com/caelyreth/untie) and the font STIX Two Math. No browser engine and no network connection are necessary.

Two forms are available:
- **Inline formula**: `$...$` in a line of text.
- **Formula block**: `$$...$$`, or `\[` and `\]` on lines of their own, or a code block with the tag `math`.

## Key Behaviors
- Formulas follow the colors of the **preview**.
- A formula with an error shows its source.
- Printed pages contain the formulas as vector pictures.

## Supported Features
| Feature | Example |
|---|---|
| Greek letters | `\alpha`, `\beta`, `\Gamma` |
| Operators | `\sum`, `\int`, `\prod`, `\lim` |
| Fractions and roots | `\frac{a}{b}`, `\sqrt{x}`, `\sqrt[n]{x}` |
| Indexes and powers | `x_i`, `x^2`, `x_i^2` |
| Matrices and cases | `\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, `\begin{cases} ... \end{cases}` |
| Text | `\text{some text}` |
| Delimiters | `\left( \right)` |

## Settings
| Setting | Key | Values | Default |
|---|---|---|---|
| Show TeX formulas | `math` | `true`, `false` | `true` |

## Limitations
- TeX packages (`\usepackage`, `tikz`) are not available.
- The set of commands differs from KaTeX and MathJax. Check formulas from other programs in the **preview**.

## Related Topics
- [Work with Math](../tasks/work-with-math.md)
- [Troubleshooting: Math Not Rendering](../troubleshooting/math-not-rendering.md)
