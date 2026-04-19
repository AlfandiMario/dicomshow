# PLAN: `dicomshow`

## 1. Goal

Build the smallest useful Go + Bubble Tea DICOM inspector that wraps `dcmdump` and renders a prettier, scrollable terminal view.

## 2. Delivery Strategy

Take the shortest path:

1. prove backend execution against sample files
2. parse `dcmdump` output into rows
3. render rows in Bubble Tea with less-style scrolling
4. add search and only the minimum interaction needed for daily use

Anything beyond that is scope creep.

## 3. Milestones

### Milestone 1: Skeleton CLI

Deliverables:

- Go module initialized
- main entrypoint
- CLI accepts a file path
- app locates `dcmtk/dcmdump` or `dcmdump` in `PATH`
- clear startup and error messages

Exit criteria:

- command can run `dcmdump` successfully against one sample file

### Milestone 2: Dump runner

Deliverables:

- isolated package/function for running `dcmdump`
- captured stdout/stderr/exit code
- tests for missing binary and failed command cases

Exit criteria:

- raw dump text is available reliably from Go

### Milestone 3: Parser

Deliverables:

- line classifier
- depth tracker for sequences and items
- row model for rendering
- summary field extraction
- golden tests using sample output

Exit criteria:

- sample output becomes a stable list of rows with correct nesting

### Milestone 4: Bubble Tea renderer

Deliverables:

- header with key metadata
- scrollable viewport
- styled rows with indentation and colors
- footer/help line
- inline match highlighting

Exit criteria:

- full sample file is readable in the terminal without raw clutter

### Milestone 5: Minimum interaction polish

Deliverables:

- `q` / `ctrl+c` quit
- up/down or viewport scrolling
- `/` search prompt
- `Enter` confirms search
- `n` / `N` next and previous match
- `--no-color` flag
- raw fallback for unknown lines

Exit criteria:

- daily debugging use feels straightforward and searchable

### Milestone 6: Packaging cleanup

Deliverables:

- README with usage
- sample commands
- final pass on naming and code layout

Exit criteria:

- repo is understandable by another developer in a few minutes

## 4. Suggested Package Layout

Keep it flat and boring:

```text
cmd/dicomshow/main.go
internal/dump/
internal/parse/
internal/model/
internal/ui/
samples/
```

Do not create ten packages for a tiny tool.

## 5. Implementation Order

1. bootstrap Go module and command entry
2. implement binary discovery and dump execution
3. capture one real sample output as test fixture
4. implement tolerant line parser
5. implement row rendering in Bubble Tea
6. add search and no-color options
7. write docs and polish

## 6. Technical Decisions

### Decision: use subprocess, not native DICOM parsing

Reason:

- lower risk
- faster delivery
- easier verification against trusted output

### Decision: Bubble Tea for rendering

Reason:

- gives scrolling and terminal state management cleanly
- still lightweight enough for this scope

### Decision: best-effort parser

Reason:

- `dcmdump` output can vary
- losing one parsed field is acceptable; losing the line is not

## 7. Test Plan

Automated:

- unit tests for line parsing
- unit tests for depth transitions
- unit tests for summary extraction
- unit tests for search matching and match navigation
- golden tests for representative sample dump segments

Manual:

- run app on every file under `samples/`
- resize terminal narrow and wide
- compare output against raw `dcmdump`
- confirm errors are readable when file path is wrong or binary is missing

## 8. Risks

- parser overfitting to one sample
- spending too much time on color/themes
- overcomplicating keyboard interaction or search behavior

Countermeasure:

- use multiple sample files early
- keep one default theme first
- cap interaction scope to scroll, quit, search, and next/previous match

## 9. Definition of Done

The work is done when:

- a user can run `dicomshow <file>`
- the app reliably shells out to `dcmdump`
- nested sequences/items are clearly rendered
- important metadata is visible at the top
- `/` search works with inline highlighting
- unknown lines still appear instead of breaking the UI
- tests cover the parser enough to refactor safely

## 10. Explicitly Deferred

- DICOM write/edit support
- image preview
- compare mode
- collapsible tree UI
- JSON export
- native DICOM decoding in Go
