cmake_minimum_required(VERSION 3.16)
project(fast-floating-point-parser LANGUAGES CXX)
add_executable(fast-floating-point-parser main.cpp)
target_compile_features(fast-floating-point-parser PRIVATE cxx_std_17)
