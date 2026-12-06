#include <algorithm>
#include <array>
#include <cstdint>
#include <iostream>
#include <queue>
#include <string>
#include <tuple>
#include <unordered_map>
#include <utility>
#include <vector>

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);
    using Id = std::uint64_t;
    using Entry = std::tuple<int,int,Id>;
    std::array<std::priority_queue<Entry>,2> queues;
    std::unordered_map<Id,std::uint64_t> remaining;
    std::vector<std::pair<Id,std::uint64_t>> fills;
    int count;
    std::cin >> count;
    for (int sequence = 0; sequence < count; ++sequence) {
        std::string event;
        std::cin >> event;
        if (event == "ADD") {
            Id id;
            char side;
            int price;
            std::uint64_t qty;
            std::cin >> id >> side >> price >> qty;
            const auto index = side == 'B' ? 0 : 1;
            queues[index].emplace(index == 0 ? price : -price, -sequence, id);
            remaining.emplace(id,qty);
        } else if (event == "CANCEL") {
            Id id;
            std::uint64_t qty;
            std::cin >> id >> qty;
            remaining.at(id) -= qty;
        } else {
            char side;
            std::uint64_t qty;
            std::cin >> side >> qty;
            auto& queue = queues[side == 'B' ? 0 : 1];
            fills.clear();
            while (qty != 0) {
                const auto id = std::get<2>(queue.top());
                auto& left = remaining.at(id);
                if (left == 0) {
                    queue.pop();
                } else {
                    const auto take = std::min(qty,left);
                    qty -= take;
                    left -= take;
                    fills.emplace_back(id,take);
                }
            }
            std::cout << fills.size();
            for (const auto& [id,take] : fills) {
                std::cout << ' ' << id << ' ' << take;
            }
            std::cout << '\n';
        }
    }
}
