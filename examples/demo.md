# mertty demo

Open this file with `mertty examples/demo.md`, then resize the window and watch
the diagrams re-fit. Move between them with `n` and `p`.

A small flowchart. It has room to spread, so it grows and shrinks with the pane:

```mermaid
flowchart LR
  A[Open file] --> B[Find diagrams]
  B --> C[Render]
  C --> D[Fit to pane]
```

A state machine (rewritten to graph form under the hood):

```mermaid
stateDiagram-v2
  [*] --> Idle
  Idle --> Loading: open
  Loading --> Ready: parsed
  Ready --> Idle: reload
  Ready --> [*]: quit
```

A sequence diagram. Its node boxes set a hard floor on width, so on a narrow
pane it stops shrinking and scrolls instead. Use the arrow keys; the status bar
shows ◀▶ when there is more to the side:

```mermaid
sequenceDiagram
  participant U as User
  participant M as mertty
  participant R as mermaid-ascii
  U->>M: open file
  M->>R: render block
  R-->>M: box-art
  M-->>U: fitted diagram
```
