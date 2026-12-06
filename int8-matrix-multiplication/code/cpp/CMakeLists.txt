cmake_minimum_required(VERSION 3.16)
project(int8-matrix-multiplication LANGUAGES CXX)

add_executable(int8-matrix-multiplication main.cpp)
target_compile_features(int8-matrix-multiplication PRIVATE cxx_std_17)
