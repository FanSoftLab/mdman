# Math Not Rendering

## Symptom
The **preview** shows the source of a formula.

## Verified Cause(s)

| Cause | Evidence |
|---|---|
| The setting is off | No formula shows |
| Error in the syntax | For example a missing brace: `\frac{a` |
| The command is not known | For example `\usepackage` or `\nosuch` |
| The signs do not match | A space after the first `$`, or no second `$` |

## Corrective Actions
1. Turn on **Show TeX formulas** in **Settings**.
2. Check that `$` touches the formula on both sides: `$x$`, not `$ x $`.
3. Put `$$` on lines of their own for a block.
4. Remove commands one at a time to find the one that is not known.

## Escalation
When a correct formula does not show, report it at [GitHub Issues](https://github.com/FanSoftLab/mdman/issues) with its source.

## Related Topics
- [Work with Math](../tasks/work-with-math.md)
- [Concept: TeX Math](../concepts/tex-math.md)
