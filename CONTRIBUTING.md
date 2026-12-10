# Contributing

1. Install Go (the version in `go.mod`; 1.22 is the last one that runs on macOS 10.15) and Chrome or Chromium.
2. `make check` must pass before a change is ready. It is what CI runs.
3. Keep changes small and focused; add or update tests next to the code (`*_test.go`).
4. Follow [docs/CODE-STYLE.md](docs/CODE-STYLE.md) and the package rules in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
5. Commit messages: a short imperative subject, then a body that says why when it is not obvious.

Platform code (`internal/platform`, `*_darwin.go`, `*_linux.go`, `*_windows.go`) can only be compiled for the other
systems on your machine; `make vet` does that for all five targets. If you changed it, say which systems you ran it on.

By contributing you agree that your contribution is licensed under the MIT License of this repository (see `LICENSE`).
