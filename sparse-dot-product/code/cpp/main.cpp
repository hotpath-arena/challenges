#include <cstdint>
#include <iostream>
#include <vector>

struct Pair {
    std::int32_t index;
    std::int32_t value;
};

std::vector<Pair> read_vector(std::size_t count) {
    std::vector<Pair> vector(count);
    for (auto& pair : vector) {
        std::cin >> pair.index >> pair.value;
    }
    return vector;
}

std::int64_t dot(const std::vector<Pair>& a, const std::vector<Pair>& b) {
    std::int64_t sum = 0;
    std::size_t i = 0;
    std::size_t j = 0;
    while (i < a.size() && j < b.size()) {
        // The smaller index cannot match: the other vector only increases.
        if (a[i].index < b[j].index) {
            ++i;
        } else if (a[i].index > b[j].index) {
            ++j;
        } else {
            sum += static_cast<std::int64_t>(a[i].value) * b[j].value;
            ++i;
            ++j;
        }
    }
    return sum;
}

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);
    std::size_t n = 0;
    std::size_t m = 0;
    std::cin >> n >> m;
    const auto a = read_vector(n);
    const auto b = read_vector(m);
    std::cout << dot(a, b) << '\n';
}
