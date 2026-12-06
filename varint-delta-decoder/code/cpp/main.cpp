#include <array>
#include <cstdint>
#include <iostream>

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);
    std::array<char, 64 * 1024> buffer;
    std::uint64_t total = 0, value = 0;
    unsigned shift = 0;
    do {
        std::cin.read(buffer.data(), buffer.size());
        for (std::streamsize i = 0; i < std::cin.gcount(); ++i) {
            auto byte = static_cast<unsigned char>(buffer[i]);
            value |= std::uint64_t(byte & 0x7f) << shift;
            if ((byte & 0x80) != 0) {
                shift += 7;
            } else {
                total += value;
                std::cout << total << '\n';
                value = 0;
                shift = 0;
            }
        }
    } while (std::cin);
}
