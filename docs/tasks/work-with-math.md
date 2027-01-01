# Work with Math

## Goal
Insert formulas in a **note**.

## Prerequisites
- A **note** is open and the **preview** shows.
- **Show TeX formulas** is on in **Settings**.

## Procedure

### Formula in a Line
1. Select the formula, or put the cursor where it goes.
2. Click **Inline formula** (`∑`) in the **toolbar**.
3. Type TeX between the signs: `$E = mc^2$`.

### Formula Block
1. Put the cursor on an empty line.
2. Click **Formula block** (`∫`) in the **toolbar**.
3. Type TeX between the `$$` lines:
   ```latex
   $$
   \int_{-\infty}^{\infty} e^{-x^2} dx = \sqrt{\pi}
   $$
   ```

### Common Patterns
- Fractions and roots: `\frac{a}{b}`, `\sqrt[3]{y}`
- Sums and integrals: `\sum_{i=1}^{n} i`, `\int_{0}^{1} f(x) dx`
- Text: `v_{\text{initial}}`
- Matrix:
  ```latex
  $$
  \begin{pmatrix}
  a & b \\
  c & d
  \end{pmatrix}
  $$
  ```

## Expected Result
The **preview** shows formatted formulas.

## Recovery / Common Errors

| Error / Situation | Cause | Corrective Action |
|---|---|---|
| The source shows, not the formula | Error, or a command that mdman does not know | See [Math Not Rendering](../troubleshooting/math-not-rendering.md) |

## Related Topics
- [Concept: TeX Math](../concepts/tex-math.md)
- [Reference: Markdown Syntax Supported](../reference/markdown-syntax.md)
