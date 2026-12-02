# fs-explorer

`fs-explorer` is a Go command-line tool that lists the immediate entries in a directory. It includes hidden entries, sorts by name, and appends `/` to directory names.

## Build

Use Go 1.27.4 or newer.

```sh
go build .
```

## Usage

```sh
./fs-explorer
./fs-explorer /path/to/directory
./fs-explorer -- -directory
./fs-explorer --help
```

With no path, the command lists the current directory. Use `--` before a path that starts with a dash. The command exits with status 1 if it cannot complete the listing or status 2 if the arguments are invalid.

## Tests

```sh
go test ./...
```
