cmake_minimum_required(VERSION 3.16)
project(integer_parsing LANGUAGES CXX)

add_executable(integer-parsing main.cpp)
target_compile_features(integer-parsing PRIVATE cxx_std_17)
