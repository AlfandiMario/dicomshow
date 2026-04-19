# dicomshow

Terminal DICOM inspector built with Go + Bubble Tea. It shells out to `dcmdump` and renders a readable, searchable view.

## Usage

```bash
go run ./cmd/dicomshow -- samples/70602277/6220DFF1/9EF146D6
go run ./cmd/dicomshow --no-color -- samples/70602277/6220DFF1/9EF146D6
go run ./cmd/dicomshow --raw -- samples/70602277/6220DFF1/9EF146D6
```

## Controls

- `q` or `ctrl+c`: quit
- `/`: search
- `enter`: confirm search
- `n` / `N`: next/previous match
- `w`: toggle wrapping mode

## dcmdump lookup order

1. `./dcmtk/dcmdump`
2. `dcmdump` from `PATH`
