#include <iostream>
#include <iterator>
#include <string>

int count_utf8(const std::string& data) {
    int count = 0;
    for (std::size_t i = 0; i < data.size(); ++count) {
        auto lead = static_cast<unsigned char>(data[i]);
        std::size_t width;
        unsigned char low = 0x80, high = 0xbf;
        if (lead < 0x80) {
            ++i;
            continue;
        } else if (lead >= 0xc2 && lead <= 0xdf) {
            width = 2;
        } else if (lead >= 0xe0 && lead <= 0xef) {
            width = 3;
            if (lead == 0xe0) low = 0xa0;
            if (lead == 0xed) high = 0x9f;
        } else if (lead >= 0xf0 && lead <= 0xf4) {
            width = 4;
            if (lead == 0xf0) low = 0x90;
            if (lead == 0xf4) high = 0x8f;
        } else {
            return -1;
        }
        if (data.size() - i < width) return -1;
        auto second = static_cast<unsigned char>(data[i + 1]);
        if (second < low || second > high) return -1;
        for (std::size_t j = 2; j < width; ++j) {
            auto b = static_cast<unsigned char>(data[i + j]);
            if (b < 0x80 || b > 0xbf) return -1;
        }
        i += width;
    }
    return count;
}

int main() {
    std::ios::sync_with_stdio(false);
    const std::string data{std::istreambuf_iterator<char>(std::cin), {}};
    const int count = count_utf8(data);
    if (count < 0) std::cout << "INVALID\n";
    else std::cout << count << '\n';
}
