cmake_minimum_required(VERSION 3.16)
project(json-structural-scanner LANGUAGES CXX)

add_executable(json-structural-scanner main.cpp)
target_compile_features(json-structural-scanner PRIVATE cxx_std_17)
