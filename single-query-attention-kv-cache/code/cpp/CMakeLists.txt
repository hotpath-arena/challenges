cmake_minimum_required(VERSION 3.16)
project(single-query-attention-kv-cache LANGUAGES CXX)
add_executable(single-query-attention-kv-cache main.cpp)
target_compile_features(single-query-attention-kv-cache PRIVATE cxx_std_17)
