# ticket browser

Standalone TUI browser for `.tickets/` directories.

## Run

```bash
cd browser
go build -o ticket-browser .
./ticket-browser --tickets-dir ..
```

The app also respects `TICKETS_DIR`, or searches upward for a `.tickets/` directory if no flag is given.
Use `--theme light` if your terminal uses a light background.

`go run` works, but it includes compile/link time. For normal use, build once and run the binary.

## Debug Input

To capture raw key events and terminal context:

```bash
./ticket-browser --tickets-dir /path/to/.tickets --debug-keys --debug-log /tmp/ticket-browser.log
```

Reproduce the input issue, quit, and inspect `/tmp/ticket-browser.log`.

## Keys

- `tab`: switch focus between tree and preview
- `j` / `k`: move selection or scroll preview
- `h` / `l`: collapse or expand tree nodes
- `u` / `d`: half-page preview scroll
- `r`: reload tickets from disk
- `q`: quit
