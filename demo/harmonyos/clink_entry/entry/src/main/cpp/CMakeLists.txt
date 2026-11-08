cmake_minimum_required(VERSION 3.4.1)
project(shieldtunnel)

set(NATIVERENDER_ROOT_PATH ${CMAKE_CURRENT_SOURCE_DIR})

add_library(shieldtunnel SHARED
    shield_napi_module.cpp
    shield_jni_stub.cpp
    shield_jni_mobile_stub.cpp
)

target_include_directories(shieldtunnel PRIVATE ${NATIVERENDER_ROOT_PATH})

target_link_libraries(shieldtunnel PUBLIC libace_napi.z.so)
