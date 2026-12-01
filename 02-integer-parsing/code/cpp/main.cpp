#include <cstdint>
#include <iostream>

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);

    std::uint64_t sum = 0;
    std::int64_t value;
    while (std::cin >> value) {
        sum += static_cast<std::uint64_t>(value);
    }
    if (!std::cin.eof()) {
        return 1;
    }

    // Print the signed interpretation without implementation-defined casts.
    if (sum >> 63) {
        std::cout << '-' << (std::uint64_t{0} - sum) << '\n';
    } else {
        std::cout << sum << '\n';
    }
}
