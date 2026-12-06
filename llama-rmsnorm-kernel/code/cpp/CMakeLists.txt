cmake_minimum_required(VERSION 3.16)
project(llama-rmsnorm-kernel LANGUAGES CXX)
add_executable(llama-rmsnorm-kernel main.cpp)
target_compile_features(llama-rmsnorm-kernel PRIVATE cxx_std_17)
