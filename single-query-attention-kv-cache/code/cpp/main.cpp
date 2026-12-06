#include <algorithm>
#include <cmath>
#include <cstdint>
#include <cstring>
#include <iomanip>
#include <iostream>
#include <limits>
#include <vector>

std::uint32_t word() {
    unsigned char b[4]{};
    std::cin.read(reinterpret_cast<char*>(b),4);
    return std::uint32_t(b[0]) | (std::uint32_t(b[1]) << 8) |
           (std::uint32_t(b[2]) << 16) | (std::uint32_t(b[3]) << 24);
}

std::vector<double> tensor(std::size_t count) {
    std::vector<double> result(count);
    for (auto& x : result) {
        const auto bits = word();
        float value;
        std::memcpy(&value,&bits,sizeof(value));
        x = value;
    }
    return result;
}

int main() {
    std::ios::sync_with_stdio(false);
    const auto g = word(), t = word(), d = word();
    const auto q = tensor(4*g*d), k = tensor(g*t*d), v = tensor(g*t*d);
    const double scale = 1/std::sqrt(double(d));
    std::vector<double> scores(t), row(d);
    std::cout << std::fixed << std::setprecision(9);
    for (unsigned h = 0; h < 4*g; ++h) {
        const auto start = h/4*t*d;
        double maximum = -std::numeric_limits<double>::infinity();
        for (unsigned p = 0; p < t; ++p) {
            double dot = 0;
            for (unsigned i = 0; i < d; ++i) {
                dot += q[h*d+i]*k[start+p*d+i];
            }
            scores[p] = dot*scale;
            maximum = std::max(maximum,scores[p]);
        }
        std::fill(row.begin(),row.end(),0);
        double total = 0;
        for (unsigned p = 0; p < t; ++p) {
            const double weight = std::exp(scores[p]-maximum);
            total += weight;
            for (unsigned i = 0; i < d; ++i) {
                row[i] += weight*v[start+p*d+i];
            }
        }
        for (unsigned i = 0; i < d; ++i) {
            if (i != 0) std::cout << ' ';
            std::cout << row[i]/total;
        }
        std::cout << '\n';
    }
}
