# Quantized Dot Product — Q4_K × Q8_K

Compute row-wise dot products from the GGML Q4_K and Q8_K block layouts.

| Language | Starter |
| --- | --- |
| Go | [code/go](code/go/) |
| Rust | [code/rust](code/rust/) |
| C++ | [code/cpp](code/cpp/) |

Run `make check` and `make bench` from the Starter directory. For C++,
pass `BIN=quantized-dot-product-q4k-q8k` to name the CMake target.
