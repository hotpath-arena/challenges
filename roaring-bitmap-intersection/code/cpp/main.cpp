#include <cstdint>
#include <iostream>
#include <iterator>
#include <vector>

struct Container {
    std::uint16_t key;
    unsigned count;
    const unsigned char* data;
};

unsigned half(const unsigned char* p) {
    return unsigned(p[0]) | (unsigned(p[1]) << 8);
}

std::uint32_t word(const unsigned char* p) {
    return half(p) | (std::uint32_t(half(p+2)) << 16);
}

std::vector<Container> containers(const unsigned char* data) {
    const auto n = word(data+4);
    std::vector<Container> result;
    result.reserve(n);
    for (unsigned i = 0; i < n; ++i) {
        const auto key = std::uint16_t(half(data+8+4*i));
        const auto count = half(data+10+4*i)+1;
        result.push_back({key,count,data+word(data+8+4*(n+i))});
    }
    return result;
}

std::uint64_t overlap(Container a, Container b) {
    std::uint64_t count = 0;
    if (a.count > 4096 && b.count > 4096) {
        for (unsigned i = 0; i < 8192; ++i) {
            unsigned mask = a.data[i] & b.data[i];
            while (mask != 0) {
                mask &= mask - 1;
                ++count;
            }
        }
    } else if (a.count <= 4096 && b.count <= 4096) {
        for (unsigned i = 0, j = 0; i < a.count && j < b.count;) {
            const auto x = half(a.data+2*i);
            const auto y = half(b.data+2*j);
            if (x == y) ++count;
            if (x <= y) ++i;
            if (y <= x) ++j;
        }
    } else {
        if (a.count > 4096) return overlap(b,a);
        for (unsigned i = 0; i < a.count; ++i) {
            const auto x = half(a.data+2*i);
            if (b.data[x/8] & (1u << (x%8))) ++count;
        }
    }
    return count;
}

int main() {
    std::ios::sync_with_stdio(false);
    const std::vector<unsigned char> data((std::istreambuf_iterator<char>(std::cin)), {});
    const auto a = containers(data.data()+8);
    const auto b = containers(data.data()+8+word(data.data()));
    std::uint64_t total = 0;
    for (std::size_t i = 0, j = 0; i < a.size() && j < b.size();) {
        if (a[i].key == b[j].key) total += overlap(a[i],b[j]);
        if (a[i].key < b[j].key) ++i;
        else if (a[i].key > b[j].key) ++j;
        else {
            ++i;
            ++j;
        }
    }
    std::cout << total << '\n';
}
