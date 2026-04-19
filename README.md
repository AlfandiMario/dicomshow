# dicomshow

`dicomshow` is a fast terminal DICOM inspector for developers.  
It wraps `dcmdump`, then renders output with better structure, color, and search.

## Features

- readable table-like DICOM dump
- nested sequence/item indentation
- interactive search (`/`, `n`, `N`)
- `--raw` fallback and `--no-color` mode
- works on Linux, macOS, and Windows

## Requirements

- Go 1.24+
- `dcmdump` available from:
1. `./dcmtk/dcmdump` (bundled in this repo), or
2. `dcmdump` in your `PATH`

## Installation

### Option 1: Download prebuilt binary (recommended)

Download the latest asset from GitHub Releases for your OS/arch.

### Option 2: Build from source

```bash
git clone https://github.com/<your-org>/dicomshow.git
cd dicomshow
make build
```

Cross-platform builds:

```bash
make build-all
```

## Usage

```bash
./dist/dicomshow samples/1-001.dcm
./dist/dicomshow --no-color samples/1-001.dcm
./dist/dicomshow --raw samples/1-001.dcm
```

Or run directly:

```bash
go run ./cmd/dicomshow -- samples/1-001.dcm
```

## Keyboard Controls

- `q` / `ctrl+c`: quit
- `/`: start search
- `enter`: confirm search
- `n` / `N`: next / previous match
- `w`: toggle wrap

## Release

This repo uses tag-based release automation via GitHub Actions.

- first tag: `v0.0.1`
- next tags: `v0.0.2`, `v0.1.0`, etc.

Create a release tag:

```bash
git tag v0.0.1
git push origin v0.0.1
```
