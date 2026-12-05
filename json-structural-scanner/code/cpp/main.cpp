#include <iostream>
#include <iterator>
#include <string>

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);
    const std::string data{std::istreambuf_iterator<char>(std::cin), {}};
    bool in_string = false, escaped = false, first = true;
    for (std::size_t offset = 0; offset < data.size(); ++offset) {
        char byte = data[offset];
        if (in_string) {
            if (escaped) escaped = false;
            else if (byte == '\\') escaped = true;
            else if (byte == '"') in_string = false;
        } else if (byte == '"') {
            in_string = true;
        } else if (byte == '{' || byte == '}' || byte == '[' ||
                   byte == ']' || byte == ':' || byte == ',') {
            if (!first) std::cout << ' ';
            first = false;
            std::cout << offset;
        }
    }
    std::cout << '\n';
}
