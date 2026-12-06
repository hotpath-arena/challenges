cmake_minimum_required(VERSION 3.16)
project(quantized-dot-product-q4k-q8k LANGUAGES CXX)
add_executable(quantized-dot-product-q4k-q8k main.cpp)
target_compile_features(quantized-dot-product-q4k-q8k PRIVATE cxx_std_17)
