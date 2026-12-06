#include <cmath>
#include <cstdint>
#include <cstring>
#include <iomanip>
#include <iostream>
#include <utility>
#include <vector>

using Byte = unsigned char;

std::uint32_t word(const Byte* b) {
    return std::uint32_t(b[0]) | (std::uint32_t(b[1]) << 8) |
           (std::uint32_t(b[2]) << 16) | (std::uint32_t(b[3]) << 24);
}

double half(const Byte* b) {
    const unsigned bits = unsigned(b[0]) | (unsigned(b[1]) << 8);
    const int exponent = (bits >> 10) & 31;
    const unsigned fraction = bits & 1023;
    const double value = exponent == 0 ? std::ldexp(double(fraction),-24)
                                      : std::ldexp(double(1024+fraction),exponent-25);
    return bits >> 15 ? -value : value;
}

std::pair<unsigned,unsigned> scale_minimum(const Byte* s, unsigned g) {
    if (g < 4) return {s[g] & 63u, s[g+4] & 63u};
    return {(s[g+4] & 15u) | ((s[g-4] >> 6) << 4),
            unsigned(s[g+4] >> 4) | ((s[g] >> 6) << 4)};
}

double dot(const Byte* q, const Byte* a) {
    const auto d = half(q), dmin = half(q+2);
    const auto encoding = word(a);
    float delta;
    std::memcpy(&delta,&encoding,sizeof(delta));
    double sum = 0;
    for (unsigned g = 0; g < 8; ++g) {
        const auto [scale,minimum] = scale_minimum(q+4,g);
        for (unsigned i = 0; i < 32; ++i) {
            const unsigned quant = (q[16+g/2*32+i] >> (4*(g%2))) & 15;
            const double weight = d*scale*quant - dmin*minimum;
            const int raw = a[4+g*32+i];
            const double activation = double(delta)*(raw < 128 ? raw : raw-256);
            sum += weight*activation;
        }
    }
    return sum;
}

int main() {
    std::ios::sync_with_stdio(false);
    Byte header[8]{};
    std::cin.read(reinterpret_cast<char*>(header),8);
    const auto rows = word(header), blocks = word(header+4);
    std::vector<Byte> activations(292*blocks);
    std::cin.read(reinterpret_cast<char*>(activations.data()),activations.size());
    std::cout << std::fixed << std::setprecision(9);
    for (unsigned row = 0; row < rows; ++row) {
        double sum = 0;
        Byte weights[144];
        for (unsigned block = 0; block < blocks; ++block) {
            std::cin.read(reinterpret_cast<char*>(weights),144);
            sum += dot(weights,activations.data()+block*292);
        }
        std::cout << sum << '\n';
    }
}
