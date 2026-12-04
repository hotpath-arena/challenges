# Sparse Dot Product

Add up the products at indices shared by two vectors.

| Language | Starter | Build from the Starter directory | Executable |
| --- | --- | --- | --- |
| Go | [code/go](code/go/) | `go build -o /tmp/sparse-dot-go .` | `/tmp/sparse-dot-go` |
| Rust | [code/rust](code/rust/) | `cargo build --release --offline --locked` | `./target/release/sparse-dot-product` |
| C++ | [code/cpp](code/cpp/) | `cmake -S . -B /tmp/sparse-dot-cpp -DCMAKE_BUILD_TYPE=Release && cmake --build /tmp/sparse-dot-cpp` | `/tmp/sparse-dot-cpp/sparse-dot-product` |

From a Starter directory, run the executable with
`< ../../data/sample/example.in` to print `6`. From a machine with the
judge build target, use `make check` to check both samples and
`make bench` to time the public Benchmark Input.

The Starters scan the sorted vectors with one pointer per vector. If the
current indices differ, advance the pointer at the smaller index. Every
remaining index in the other vector is larger, so the smaller index cannot
match. When the indices agree, add the product and advance both pointers.
