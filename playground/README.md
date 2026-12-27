# Go Playground

A small, standalone module for experiments. It is deliberately outside the
tutorial and existing modules, so changing this package cannot affect their
builds or tests.

Run it in the Docker toolchain from the repository root:

```sh
./docker/run.sh
```

Or run it natively with Go installed:

```sh
cd playground
go run .
```

Edit `main.go` to try ideas. To add dependencies, add them to this directory's
`go.mod`; the playground's dependencies remain isolated from the tutorials.
