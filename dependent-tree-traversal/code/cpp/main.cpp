#include <charconv>
#include <cstdint>
#include <iostream>
#include <iterator>
#include <string>
#include <vector>

struct Node {
    std::uint32_t key;
    std::uint32_t child[2];
};

std::uint32_t next(const char *&cursor) {
    while (*cursor && *cursor <= ' ') {
        ++cursor;
    }
    std::uint32_t value = 0;
    while (*cursor >= '0' && *cursor <= '9') {
        value = value * 10 + (*cursor++ - '0');
    }
    return value;
}

int main() {
    std::ios::sync_with_stdio(false);
    const std::string input((std::istreambuf_iterator<char>(std::cin)), {});
    auto cursor = input.c_str();
    const auto n = next(cursor);
    const auto q = next(cursor);
    std::vector<Node> tree(n + 1);
    for (std::uint32_t id = 1; id <= n; ++id) {
        tree[id] = {next(cursor), {next(cursor), next(cursor)}};
    }

    std::string output;
    output.reserve(8 * q);
    for (std::uint32_t query = 0; query < q; ++query) {
        auto state = next(cursor);
        std::uint32_t id = 1;
        while (tree[id].child[0] != 0) {
            const auto &node = tree[id];
            const std::uint32_t mixed = state * 33u + node.key;
            state = mixed ^ (mixed >> 16);
            id = node.child[state & 1u];
        }
        char digits[10];
        const auto end = std::to_chars(digits, digits + sizeof digits, id).ptr;
        output.append(digits, end);
        output.push_back('\n');
    }
    std::cout << output;
}
