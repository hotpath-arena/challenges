cmake_minimum_required(VERSION 3.16)
project(lz4-block-decompression LANGUAGES CXX)
add_executable(lz4-block-decompression main.cpp)
target_compile_features(lz4-block-decompression PRIVATE cxx_std_17)
