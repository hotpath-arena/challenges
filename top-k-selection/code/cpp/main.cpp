#include <algorithm>
#include <cstdint>
#include <functional>
#include <iostream>
#include <vector>

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);

    std::size_t size, k;
    if (!(std::cin >> size >> k)) {
        return 1;
    }
    std::vector<std::int64_t> values(size);
    for (auto& value : values) {
        if (!(std::cin >> value)) {
            return 1;
        }
    }
    std::sort(values.begin(), values.end(), std::greater<>());

    for (std::size_t index = 0; index < k; ++index) {
        if (index > 0) {
            std::cout << ' ';
        }
        std::cout << values[index];
    }
    std::cout << '\n';
}
