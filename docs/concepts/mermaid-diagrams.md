# Mermaid Diagrams

## Purpose
Draw diagrams from text inside **notes**.

## What It Is
Mermaid is a text language for diagrams. Put the text in a code block with the tag `mermaid`, and the **preview** shows the picture. mdman draws it with the Go library [go-mermaid](https://github.com/zkrebbekx/go-mermaid), without a browser engine. The layout can differ from that of the JavaScript library Mermaid.

## Key Behaviors
- **Live update**: The picture follows the text.
- **Large view**: Click a diagram to enlarge it.
- **Colors**: Follow the **preview theme**. Printed pages use light colors.
- **Errors**: The **preview** shows the reason and the source.

## Supported Diagram Types
| Type | First Word |
|---|---|
| Flowchart | `flowchart`, `graph` |
| Sequence | `sequenceDiagram` |
| Class | `classDiagram` |
| State | `stateDiagram-v2` |
| Entity-relationship | `erDiagram` |
| Pie chart | `pie` |
| Gantt | `gantt` |
| Git graph | `gitGraph` |
| User journey | `journey` |
| Mindmap | `mindmap` |
| Timeline | `timeline` |
| Quadrant chart | `quadrantChart` |

The [documentation of go-mermaid](https://github.com/zkrebbekx/go-mermaid) has the full list.

## Settings
| Setting | Key | Values | Default |
|---|---|---|---|
| Show Mermaid diagrams | `mermaid` | `true`, `false` | `true` |

## Limitations
- The source of a diagram can have 200 KB at most.

## Related Topics
- [Work with Diagrams](../tasks/work-with-diagrams.md)
- [Troubleshooting: Diagrams Not Rendering](../troubleshooting/diagrams-not-rendering.md)
