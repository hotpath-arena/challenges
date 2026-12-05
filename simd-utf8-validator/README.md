# SIMD UTF-8 Validator

| Language | Submission subdirectory |
| --- | --- |
| Go | `simd-utf8-validator/code/go` |
| Rust | `simd-utf8-validator/code/rust` |
| C++ | `simd-utf8-validator/code/cpp` |

The input is raw bytes. Binary samples can be inspected with `od -An -tx1 data/sample/*.in`. SIMD is optional.

Run `make check` in a Starter directory to check the samples and
`make bench` to time the public Benchmark Input.

For C++, pass the target name explicitly with `make check BIN=simd-utf8-validator` or
`make bench BIN=simd-utf8-validator`.
