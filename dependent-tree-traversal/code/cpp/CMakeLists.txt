cmake_minimum_required(VERSION 3.16)
project(dependent_tree_traversal LANGUAGES CXX)

add_executable(dependent-tree-traversal main.cpp)
target_compile_features(dependent-tree-traversal PRIVATE cxx_std_17)
