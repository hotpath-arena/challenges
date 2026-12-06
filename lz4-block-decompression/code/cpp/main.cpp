#include <cassert>
#include <cstdint>
#include <iostream>
#include <vector>

using Bytes = std::vector<unsigned char>;

std::uint32_t read_word() {
    unsigned char b[4]{};
    std::cin.read(reinterpret_cast<char*>(b), 4);
    return std::uint32_t(b[0]) | (std::uint32_t(b[1]) << 8) |
           (std::uint32_t(b[2]) << 16) | (std::uint32_t(b[3]) << 24);
}

std::size_t length(const Bytes& data, std::size_t& at, std::size_t nibble) {
    auto result = nibble;
    if (nibble == 15) {
        unsigned char extra;
        do {
            extra = data[at++];
            result += extra;
        } while (extra == 255);
    }
    return result;
}

Bytes decode(const Bytes& data, std::size_t size) {
    Bytes out;
    out.reserve(size);
    std::size_t at = 0;
    while (at < data.size()) {
        const auto token = data[at++];
        const auto literals = length(data, at, token >> 4);
        out.insert(out.end(), data.begin() + at, data.begin() + at + literals);
        at += literals;
        if (at == data.size()) {
            break;
        }
        const auto offset = unsigned(data[at]) | (unsigned(data[at + 1]) << 8);
        at += 2;
        const auto count = length(data, at, token & 15) + 4;
        for (std::size_t i = 0; i < count; ++i) {
            out.push_back(out[out.size() - offset]);
        }
    }
    assert(out.size() == size);
    return out;
}

int main() {
    std::ios::sync_with_stdio(false);
    const auto blocks = read_word();
    for (std::uint32_t i = 0; i < blocks; ++i) {
        const auto compressed = read_word();
        const auto size = read_word();
        Bytes data(compressed);
        std::cin.read(reinterpret_cast<char*>(data.data()), compressed);
        const auto out = decode(data, size);
        if (!out.empty()) {
            std::cout.write(reinterpret_cast<const char*>(out.data()), out.size());
        }
    }
}
