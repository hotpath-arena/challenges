# Varint & Delta Decoder

| Language | Submission subdirectory |
| --- | --- |
| Go | `varint-delta-decoder/code/go` |
| Rust | `varint-delta-decoder/code/rust` |
| C++ | `varint-delta-decoder/code/cpp` |

The input is raw bytes. Inspect the example with `od -An -tx1 data/sample/example.in`. Use unsigned 64-bit arithmetic.

Run `make check` in a Starter directory to check the samples and
`make bench` to time the public Benchmark Input.

For C++, pass the target name explicitly with `make check BIN=varint-delta-decoder` or
`make bench BIN=varint-delta-decoder`.
