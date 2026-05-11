cmake_minimum_required(VERSION 3.16)
project(refundly_dashboard CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Drogon REQUIRED)

add_executable(refundly_dashboard
    main.cc
    controllers/AdminController.h
)

target_link_libraries(refundly_dashboard PRIVATE Drogon::Drogon)
target_include_directories(refundly_dashboard PRIVATE ${CMAKE_CURRENT_SOURCE_DIR})