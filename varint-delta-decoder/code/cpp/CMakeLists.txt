cmake_minimum_required(VERSION 3.16)
project(varint-delta-decoder LANGUAGES CXX)

add_executable(varint-delta-decoder main.cpp)
target_compile_features(varint-delta-decoder PRIVATE cxx_std_17)
