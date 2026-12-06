cmake_minimum_required(VERSION 3.16)
project(limit-order-book-replay LANGUAGES CXX)
add_executable(limit-order-book-replay main.cpp)
target_compile_features(limit-order-book-replay PRIVATE cxx_std_17)
