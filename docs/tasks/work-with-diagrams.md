# Work with Diagrams

## Goal
Insert a Mermaid **diagram** in a **note**.

## Prerequisites
- A **note** is open and the **preview** shows.
- **Show Mermaid diagrams** is on in **Settings**.

## Procedure
1. Put the cursor on an empty line.
2. Click **Insert diagram** in the **toolbar** and select a type. A code block with an example appears.
3. Edit the text of the block. The **preview** draws the **diagram** again.
4. Click the **diagram** in the **preview** to enlarge it.

### Example: Flowchart
```mermaid
flowchart TD
    A[Start] --> B{Decision}
    B -->|Yes| C[Action 1]
    B -->|No| D[Action 2]
```

### Example: Sequence Diagram
```mermaid
sequenceDiagram
    User->>System: Request
    System-->>User: Response
```

### Example: Pie Chart
```mermaid
pie showData
    "Section A" : 40
    "Section B" : 60
```

## Recovery / Common Errors

| Error / Situation | Cause | Corrective Action |
|---|---|---|
| "Error in the diagram" | Error in the syntax | Read the reason in the message and correct the text |
| The layout differs from other programs | mdman draws with go-mermaid | See [Mermaid Diagrams](../concepts/mermaid-diagrams.md) |

## Related Topics
- [Concept: Mermaid Diagrams](../concepts/mermaid-diagrams.md)
- [Troubleshooting: Diagrams Not Rendering](../troubleshooting/diagrams-not-rendering.md)
