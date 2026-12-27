# Docker toolchain and commands

Docker provides a reproducible Linux Go toolchain, including the C and C++
compilers needed by the cgo chapter. You do not need Go installed on the host.
You do need Docker with permission to access its daemon; the first run
downloads the toolchain image.

The image contains only Go and the C/C++ build tools. The repository is
bind-mounted at `/workspace` when a command runs, so edits on the host are
used immediately and no source is copied into the image. Containers run as
the host user's UID/GID.

## Commands

Run from the repository root:

```sh
./docker/run.sh                                      # run playground
./docker/run.sh run tutorial/ch00_syntax_basics      # run one Go package
./docker/run.sh run tutorial/ch05_networking         # run networking demo
./docker/run.sh test tutorial                        # test the tutorial module
./docker/run.sh test tutorial ./ch05_networking      # test one package
./docker/verify.sh                                   # test and vet all modules
```

`run.sh` builds the image if needed and prints the command it executes.
The `playground/` module is deliberately independent from `tutorial/`, `oop/`,
and `concurrency/`; scratch changes there cannot break `verify.sh`.

## Native Go is still supported

The Docker wrapper is optional. With Go 1.21 or newer installed, run
`go run .` or `go test ./...` from a module directory as usual.
