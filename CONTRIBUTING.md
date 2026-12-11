# Contributing

- Keep domain logic separate from HTTP, persistence, and process setup.
- Add focused tests for each behavior change.
- Run `go test ./...` and `go build ./...` before opening a change.
- Never commit secrets or generated data.
- Update `API.md`, `PRODUCT-SPECIFICATION.md`, and `CHANGELOG.md` for behavior changes.
