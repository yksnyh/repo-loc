# repoloc

`repoloc` is a CLI tool for measuring repository code lines and diff line counts.

## Usage

```bash
repoloc count [--root <path>] [--mode file|func] [--out <path>] [--records-only]
repoloc diff --from <ref> --to <ref> [--root <path>] [--mode file|func] [--out <path>] [--records-only]
```

## Options

- `--root <path>`
  Repository root or a single file path. Default: `.`
- `--mode file|func`
  Count by file or by function. Default: `file`
- `--out <path>`
  Write CSV to the specified path. If omitted, writes to stdout.
- `--records-only`
  Omit meta information and output records only.
- `--from <ref>`
  Diff start ref. Required for `diff`.
- `--to <ref>`
  Diff end ref. Required for `diff`.

## Examples

```bash
go test ./...

go run ./cmd/repoloc count --root . --mode file
go run ./cmd/repoloc count --root ./internal/app/count/service.go --mode file
go run ./cmd/repoloc count --root . --mode func --records-only
go run ./cmd/repoloc count --root . --out out.csv

go run ./cmd/repoloc diff --root . --from HEAD~1 --to HEAD --mode file
go run ./cmd/repoloc diff --root ./README.md --from HEAD~1 --to HEAD --records-only
```
