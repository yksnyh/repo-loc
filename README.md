# repoloc (skeleton)

## Run
```bash
go test ./...
go run ./cmd/repoloc count --root . --mode file
go run ./cmd/repoloc count --root . --out out.csv
go run ./cmd/repoloc diff --root . --from HEAD~1 --to HEAD --mode file
