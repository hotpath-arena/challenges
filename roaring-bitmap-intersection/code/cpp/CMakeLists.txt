cmake_minimum_required(VERSION 3.16)
project(roaring-bitmap-intersection LANGUAGES CXX)
add_executable(roaring-bitmap-intersection main.cpp)
target_compile_features(roaring-bitmap-intersection PRIVATE cxx_std_17)
