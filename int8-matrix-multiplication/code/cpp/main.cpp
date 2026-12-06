#include <cstdint>
#include <iostream>
#include <vector>

std::uint32_t read_dimension() {
    unsigned char bytes[4]{};
    std::cin.read(reinterpret_cast<char*>(bytes), 4);
    return std::uint32_t(bytes[0]) | (std::uint32_t(bytes[1]) << 8) |
           (std::uint32_t(bytes[2]) << 16) | (std::uint32_t(bytes[3]) << 24);
}

std::vector<std::int8_t> read_matrix(std::size_t size) {
    std::vector<std::int8_t> matrix(size);
    std::cin.read(reinterpret_cast<char*>(matrix.data()), size);
    return matrix;
}

int main() {
    std::ios::sync_with_stdio(false);
    const auto m = read_dimension();
    const auto n = read_dimension();
    const auto k = read_dimension();
    const auto a = read_matrix(m * k);
    const auto b = read_matrix(k * n);

    for (std::uint32_t i = 0; i < m; ++i) {
        for (std::uint32_t j = 0; j < n; ++j) {
            std::int32_t sum = 0;
            for (std::uint32_t p = 0; p < k; ++p) {
                sum += std::int32_t(a[i * k + p]) * std::int32_t(b[p * n + j]);
            }
            if (j > 0) {
                std::cout << ' ';
            }
            std::cout << sum;
        }
        std::cout << '\n';
    }
}
