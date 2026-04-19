# PRD: `dicomshow`

## 1. Summary

`dicomshow` is a small Go CLI/TUI for programmers who need to inspect and debug DICOM files in a terminal.

The product goal is not to replace DCMTK. The goal is to make `dcmdump` output easier to scan by adding:

- stable indentation for nested sequences/items
- aligned columns for tag, VR, value length, VM, and keyword
- color for structure and important values
- a readable layout that still feels like a terminal tool, not a GUI
- `less`-style scrolling with inline search and highlighted matches

The simplest and best first version is:

- use Go
- use Bubble Tea for the TUI shell
- use the existing `dcmtk/dcmdump` binary as the DICOM decoding backend
- parse `dcmdump` text output into a lightweight tree/list model

## 2. Problem

`dcmdump` is powerful and proven, but its plain-text output is optimized for completeness, not readability.

For debugging, developers usually want to answer questions quickly:

- what study/patient/series is this file?
- where do sequences start and end?
- which tags are empty, private, or suspicious?
- what transfer syntax and pixel data shape does this file use?
- where is the one field I care about in a long dump?

The current output makes those tasks slower than necessary, especially for large nested sequences.

## 3. Users

Primary user:

- a programmer, integration engineer, or PACS/LIS developer debugging DICOM files locally

Secondary user:

- a support engineer or technical QA person comparing metadata across files

These users already know terminal tools. They want speed and clarity, not wizard-style UX.

## 4. Goals

- Show one DICOM file in a prettier terminal layout than raw `dcmdump`.
- Preserve the information density of `dcmdump`.
- Make nested sequences much easier to follow.
- Keep startup and usage dead simple: `dicomshow <file>`.
- Keep implementation small enough for one developer to finish quickly.

## 5. Non-Goals

- No DICOM editing or writing.
- No full DICOM parser in v1.
- No image rendering or pixel preview in v1.
- No multi-pane “medical workstation” UI.
- No database, server, or background indexing.
- No dependency on external services.

## 6. Product Scope

### v1 command surface

```bash
dicomshow <path-to-dicom-file>
```

Optional v1 flags:

```bash
dicomshow --no-color <file>
dicomshow --raw <file>
```

Opinionated cut:

- `--raw` should show original `dcmdump` output inside the app or as a fallback mode.
- Search should be interactive inside the TUI with `/`, not a CLI filter flag.

## 7. Functional Requirements

### FR-1 File input

- Accept a single DICOM file path from CLI args.
- Validate the file exists and is readable.
- Show a clear terminal error if it is not.

### FR-2 Backend extraction

- Execute `dcmtk/dcmdump` if bundled locally, otherwise try `dcmdump` from `PATH`.
- Capture stdout and stderr.
- Fail fast with a clear message if `dcmdump` is unavailable or the file cannot be parsed.

### FR-3 Structured presentation

- Parse `dcmdump` text line-by-line into a presentation model.
- Preserve nesting depth for sequences and items.
- Detect ordinary tags, sequence starts, item boundaries, delimiters, comments, and pixel data blocks.
- Render rows in a table-like layout with consistent columns.

### FR-4 Readability improvements

- Indent nested rows by depth.
- Apply color rules:
  - tag numbers: subtle accent
  - VR: muted but distinct
  - keywords/names: primary readable text
  - values: normal text
  - empty values: dim
  - private tags: warning color
  - pixel data and bulk values: special highlight
- Truncate only visually when needed; preserve full value access in a detail/footer line.

### FR-5 Terminal interaction

- Support scrolling for long dumps.
- Support quitting with `q` and `ctrl+c`.
- Support `/` to enter search mode.
- Support `Enter` to confirm a search.
- Support `n` and `N` to jump between matches.
- Highlight all matching text inline.
- Highlight the active match more strongly and keep it in view.
- Support toggling line wrap or compact mode if cheap to implement.

### FR-6 Summary header

- Show a small header with high-value metadata when available:
  - file path
  - transfer syntax
  - SOP class
  - patient name / ID
  - study date
  - modality

This header should be derived from parsed rows, not a separate backend call.

### FR-7 Raw fallback

- If structured parsing fails for some lines, the app should still show the raw line instead of dropping data.
- Users should never lose visibility because the pretty renderer was too strict.

## 8. Non-Functional Requirements

- Language: Go
- UI framework: Bubble Tea
- Rendering helpers: Lip Gloss acceptable
- Performance target: open a typical single DICOM file in under 1 second on a developer machine
- Reliability target: when pretty parsing fails partially, degrade gracefully to raw text
- Portability target: Linux first; code should remain simple enough for macOS support later

## 9. Approaches Considered

### Option A: Parse raw DICOM in Go

Pros:

- no dependency on `dcmdump` at runtime
- full control over data model

Cons:

- far more work
- easy to get edge cases wrong
- duplicates mature DCMTK functionality for no real v1 gain

Verdict: reject for v1.

### Option B: Wrap `dcmdump` and prettify its text output

Pros:

- smallest build scope
- fastest path to useful output
- leverages proven DICOM decoding
- easy to compare output against a trusted tool

Cons:

- text parsing is less elegant than parsing raw binary
- some `dcmdump` formatting quirks must be tolerated

Verdict: choose this for v1.

### Option C: Start with plain CLI formatter, add TUI later

Pros:

- even simpler than Bubble Tea
- faster initial prototype

Cons:

- weaker browsing experience for long files
- harder to add scrolling, search, and detail footer cleanly

Verdict: reasonable fallback, but Bubble Tea is still simple enough and gives a better result.

## 10. Recommended Architecture

```mermaid
flowchart LR
    A[CLI args] --> B[App bootstrap]
    B --> C[Locate dcmdump binary]
    C --> D[Run dcmdump on target file]
    D --> E[Capture stdout and stderr]
    E --> F[Line parser]
    F --> G[Presentation model]
    G --> H[Bubble Tea model]
    H --> I[Styled terminal view]
```

## 11. Component Design

### 11.1 CLI/bootstrap

Responsibilities:

- parse flags
- resolve file path
- locate `dcmdump`
- start Bubble Tea app or print fatal errors

### 11.2 Dump runner

Responsibilities:

- execute `dcmdump`
- capture stdout/stderr/exit code
- return raw text safely

Interface shape:

```text
Run(filePath string) -> DumpResult
```

### 11.3 Line parser

Responsibilities:

- classify each output line
- extract best-effort fields
- compute nesting depth
- preserve original raw text for fallback rendering

Important rule:

- the parser is presentation-oriented, not a canonical DICOM parser

### 11.4 Presentation model

Responsibilities:

- store rows in render order
- keep row type, depth, columns, raw text, and search text
- expose summary fields for header generation

### 11.5 Bubble Tea UI

Responsibilities:

- viewport/scrolling
- header/footer
- search prompt and match navigation
- inline highlight rendering
- row rendering with color and alignment

## 12. Data Model

Minimal internal row model:

```text
Row {
  Type        // tag, sequence_start, item, delimiter, comment, raw
  Depth       // nesting level
  Tag         // "(0008,0018)"
  VR          // "UI"
  Length      // "# 58"
  VM          // "1"
  Keyword     // "SOPInstanceUID"
  Value       // human-readable value
  Raw         // original line
  SearchText  // normalized text for search
}
```

`SearchText` is used for TUI search, not a persistent filter mode.

This is enough. Anything more detailed in v1 is over-design.

## 13. Parsing Strategy

The parser should be deliberately forgiving.

Rules:

- keep a running depth counter
- increment depth after sequence-start and item-start lines
- decrement depth on item/sequence delimitation lines
- if a line does not match a known pattern, emit a `raw` row
- never fail the whole file because one line was odd

The sample file already shows:

- standard tags
- undefined-length sequences
- nested items
- private tags
- pixel data blocks

That is enough to justify a tolerant parser from day one.

## 14. Error Handling

Cases to handle clearly:

- file path missing
- file unreadable
- `dcmdump` binary missing
- `dcmdump` returns parse error
- parser sees unknown line format
- terminal too narrow for full table

Behavior:

- fatal setup/backend problems should stop the app with a concise message
- presentation/parser problems should degrade to raw-line display

## 15. Testing Strategy

### Unit tests

- line classification
- depth tracking
- summary extraction
- search matching behavior

### Golden tests

- sample `dcmdump` output in
- expected rendered row model out

### Manual tests

- open each sample file in `samples/`
- verify nested sequences align correctly
- verify private tags and empty fields are visually distinct
- verify narrow terminal behavior is acceptable

## 16. Success Criteria

The v1 is successful if:

- `dicomshow <sample-file>` works reliably
- the output is visibly easier to scan than raw `dcmdump`
- nested sequences are easy to follow
- users can scroll and search without friction
- the codebase stays small and understandable

## 17. Risks and Trade-Offs

- `dcmdump` text format is not a formal API, so parser logic must stay tolerant.
- Bubble Tea can tempt overbuilding. Resist panes, modal overload, and too many shortcuts.
- Shipping with a local `dcmtk/dcmdump` binary is convenient, but path handling must be explicit.

## 18. Future Revisit

Only revisit these after v1 proves useful:

- tree collapse/expand
- side-by-side raw vs pretty mode
- directory mode for comparing many files
- export to Markdown/JSON
- direct Go DICOM parsing without `dcmdump`
