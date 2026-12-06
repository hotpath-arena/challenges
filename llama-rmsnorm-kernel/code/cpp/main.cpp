#include <cmath>
#include <cstdint>
#include <cstring>
#include <iomanip>
#include <iostream>
#include <vector>

std::uint32_t read_word() {
    unsigned char bytes[4]{};
    std::cin.read(reinterpret_cast<char*>(bytes), 4);
    return std::uint32_t(bytes[0]) | (std::uint32_t(bytes[1]) << 8) |
           (std::uint32_t(bytes[2]) << 16) | (std::uint32_t(bytes[3]) << 24);
}

double read_float() {
    const auto bits = read_word();
    float value;
    std::memcpy(&value, &bits, sizeof(value));
    return value;
}

int main() {
    std::ios::sync_with_stdio(false);
    const auto rows = read_word();
    const auto width = read_word();
    std::vector<double> weights(width), row(width);
    for (double& weight : weights) {
        weight = read_float();
    }
    std::cout << std::fixed << std::setprecision(9);
    for (std::uint32_t i = 0; i < rows; ++i) {
        for (double& x : row) {
            x = read_float();
        }
        double sum = 0;
        for (double x : row) {
            sum += x * x;
        }
        const double denominator = std::sqrt(sum / width + 1e-5);
        for (std::uint32_t j = 0; j < width; ++j) {
            if (j != 0) {
                std::cout << ' ';
            }
            std::cout << row[j] * weights[j] / denominator;
        }
        std::cout << '\n';
    }
}
