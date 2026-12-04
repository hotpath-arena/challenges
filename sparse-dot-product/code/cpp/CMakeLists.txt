cmake_minimum_required(VERSION 3.16)
project(sparse_dot_product LANGUAGES CXX)

add_executable(sparse-dot-product main.cpp)
target_compile_features(sparse-dot-product PRIVATE cxx_std_17)
