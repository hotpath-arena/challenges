cmake_minimum_required(VERSION 3.16)
project(top_k_selection LANGUAGES CXX)

add_executable(top-k-selection main.cpp)
target_compile_features(top-k-selection PRIVATE cxx_std_17)
