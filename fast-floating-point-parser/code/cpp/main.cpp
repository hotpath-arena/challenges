#include <clocale>
#include <cstdint>
#include <cstdlib>
#include <cstring>
#include <iomanip>
#include <iostream>
#include <string>

int main() {
    std::ios::sync_with_stdio(false);
    std::setlocale(LC_NUMERIC, "C");
    int count;
    std::cin >> count;
    std::cout << std::hex << std::setfill('0');
    std::string token;
    for (int i = 0; i < count; ++i) {
        std::cin >> token;
        const float value = std::strtof(token.c_str(), nullptr);
        std::uint32_t bits;
        std::memcpy(&bits, &value, sizeof(bits));
        std::cout << std::setw(8) << bits << '\n';
    }
}
