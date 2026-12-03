#include <array>
#include <cstdint>
#include <iostream>

int main() {
    std::array<std::uint64_t, 256> counts{};
    std::array<char, 32 * 1024> buffer{};
    while (std::cin.read(buffer.data(), buffer.size()) || std::cin.gcount() > 0) {
        for (std::streamsize index = 0; index < std::cin.gcount(); ++index) {
            ++counts[static_cast<unsigned char>(buffer[index])];
        }
    }
    if (std::cin.bad() || !std::cin.eof()) {
        return 1;
    }

    for (std::size_t value = 0; value < counts.size(); ++value) {
        if (value > 0) {
            std::cout << ' ';
        }
        std::cout << counts[value];
    }
    std::cout << '\n';
}
