# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project goal

The end goal of this repo is a Go library that can **read and write** MS-CFB (Compound File Binary) files per `references/[MS-CFB] Compound File Binary File Format.pdf`. The current code in `olefs/` is placeholder scaffolding and does **not** implement the real format — treat it as throwaway, not as a stable API to preserve.

## Commands

- Build the demo CLI: `go build ./...`
- Run the demo CLI against a file: `go run . <olefs_file_path>` (or `go run main.go <path>`)
- Run all tests: `go test ./...`
- Run tests in the library package only: `go test ./olefs`
- Run a single test: `go test ./olefs -run TestParse_ValidFile -v`
- Run benchmarks: `go test ./olefs -bench=. -run=^$`

Module: `github.com/ElectricSaw/olefs` (Go 1.23). No external dependencies.

## Architecture

This repo is a Go library for parsing OLE FS files, plus a thin demo `main.go` that exercises it.

- `olefs/olefs.go` — the entire library lives in one file. The public surface is:
  - `Parser` — wraps either a `*os.File` (via `NewParser(path)`) or any `io.ReaderAt` (via `NewParserFromReader(reader, size)`). `Close()` only closes the file when the parser opened it itself.
  - `Parse() (*File, error)` — currently only reads `Header` (Magic[4], Version u32, FileSize u64, EntryCount u32 — all little-endian) starting at offset 0. The 20-byte minimum size check in `Parse` corresponds exactly to this layout; if the header layout changes, update that constant too.
  - Low-level readers: `ReadBytes`, `ReadUint32`, `ReadUint64`, `ValidateMagic`, `Size`. `ReadBytes` silently truncates when `offset+length` exceeds file size (returns a short slice, no error) — tests rely on this behavior.
  - Sentinel errors: `ErrInvalidFile`, `ErrFileTooSmall`, `ErrInvalidOffset`, `ErrReadFailed`, `ErrInvalidMagic`. Wrap with `fmt.Errorf("...: %w", ...)` so callers can `errors.Is` them.
- `main.go` — `package main` in the repo root; just demonstrates the parser. Not part of the library API.
- `olefs/olefs_test.go` — table of unit tests + two benchmarks. Tests build their own binary fixtures via `createTestFile` (temp file) and read them back; there are no on-disk fixture files.

### Format target and current state

`references/[MS-CFB] Compound File Binary File Format.pdf` is the authoritative spec — consult it for sector size, DIFAT/FAT/mini-FAT, directory entries, stream layout, etc. The library must eventually support both **reading** and **writing** CFB files (round-trip).

The current `Header` layout in `olefs.go` is a **placeholder** and does not match MS-CFB. Real MS-CFB headers begin with the 8-byte signature `D0 CF 11 E0 A1 B1 1A E1`, not a 4-byte ASCII magic, and the field layout is entirely different. The `ValidateMagic` call site in `Parse` is commented out, and tests assert the placeholder `"OLEF"` magic. When implementing real CFB parsing, expect to rewrite `Header`, the 20-byte minimum, the offsets in `parseHeader`, and the corresponding tests together — and design the API around both read and write paths from the start, rather than bolting writes on later.
