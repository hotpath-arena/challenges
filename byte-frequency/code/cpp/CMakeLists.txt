cmake_minimum_required(VERSION 3.16)
project(byte_frequency LANGUAGES CXX)

add_executable(byte-frequency main.cpp)
target_compile_features(byte-frequency PRIVATE cxx_std_17)
