# Diagrams Not Rendering

## Symptom
The **preview** shows the source of a **diagram** or the message "Error in the diagram".

## Verified Cause(s)

| Cause | Evidence |
|---|---|
| The setting is off | The block looks like code, without a message |
| Error in the syntax | The message gives the reason |
| The type is not supported | The message names the first word of the **diagram** |
| The source is over 200 KB | "the diagram is too large" |

## Corrective Actions
1. Turn on **Show Mermaid diagrams** in **Settings**.
2. Check that the block starts with ```` ```mermaid ````.
3. Correct the line that the message names.
4. Compare the first word with the [supported types](../concepts/mermaid-diagrams.md).
5. Divide a large **diagram** into smaller ones.

## Escalation
The library go-mermaid does not know all of Mermaid. When a **diagram** works in the [Mermaid Live Editor](https://mermaid.live) but not in mdman, report it at [GitHub Issues](https://github.com/FanSoftLab/mdman/issues) with its source.

## Related Topics
- [Work with Diagrams](../tasks/work-with-diagrams.md)
- [Concept: Mermaid Diagrams](../concepts/mermaid-diagrams.md)
