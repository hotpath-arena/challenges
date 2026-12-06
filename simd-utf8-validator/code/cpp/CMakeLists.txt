cmake_minimum_required(VERSION 3.16)
project(simd-utf8-validator LANGUAGES CXX)

add_executable(simd-utf8-validator main.cpp)
target_compile_features(simd-utf8-validator PRIVATE cxx_std_17)
