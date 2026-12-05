# Dependent Tree Traversal

Follow one root-to-leaf path for each seed. The state you compute at a node
determines which child you visit next.

| Language | Starter | Build from the Starter directory | Executable |
| --- | --- | --- | --- |
| Go | [code/go](code/go/) | `go build -o /tmp/dependent-tree-go .` | `/tmp/dependent-tree-go` |
| Rust | [code/rust](code/rust/) | `cargo build --release --offline --locked` | `./target/release/dependent-tree-traversal` |
| C++ | [code/cpp](code/cpp/) | `cmake -S . -B /tmp/dependent-tree-cpp -DCMAKE_BUILD_TYPE=Release && cmake --build /tmp/dependent-tree-cpp` | `/tmp/dependent-tree-cpp/dependent-tree-traversal` |

From a Starter directory, run the executable with
`< ../../data/sample/example.in` to print 3, 4, and 5 on separate lines.
Use `make check BIN=dependent-tree-traversal` to compare both samples
with their answer files and `make bench BIN=dependent-tree-traversal`
to time the public Benchmark Input.

Each Starter stores nodes in a flat array indexed by input ID and processes
one seed at a time. Every step uses the updated state to select a child.
