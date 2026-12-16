cmake_minimum_required(VERSION 3.20)
project(AFE_FCNT LANGUAGES CXX)

# fw/AFE_FCNT 배치를 기본으로 하고, 예제처럼 fw 옆에 둔 경우도 지원한다.
get_filename_component(parent_dir "${CMAKE_CURRENT_SOURCE_DIR}/.." ABSOLUTE)
if(EXISTS "${parent_dir}/fw/include/fw/ipc_header.hpp")
    set(parent_dir "${parent_dir}/fw")
endif()
set(FW_SOURCE "${parent_dir}" CACHE PATH "FW source tree")
if(NOT EXISTS "${FW_SOURCE}/include/fw/ipc_header.hpp")
    message(FATAL_ERROR "Set -DFW_SOURCE=/path/to/fw")
endif()
add_subdirectory("${FW_SOURCE}" fw-build EXCLUDE_FROM_ALL)

add_executable(AFE_FCNT
    main.cpp
    app.cpp
    # 새 .cpp 파일은 이곳에 추가한다.
)
target_compile_features(AFE_FCNT PRIVATE cxx_std_17)
target_link_libraries(AFE_FCNT PRIVATE fw)
set_target_properties(AFE_FCNT PROPERTIES SUFFIX ".elf")

# FW의 Linux x86_64 빌드와 같은 메모리 모델을 사용한다.
if(CMAKE_SYSTEM_PROCESSOR MATCHES "x86_64|AMD64" AND CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
    target_compile_options(AFE_FCNT PRIVATE -mcmodel=medium)
    target_link_options(AFE_FCNT PRIVATE -mcmodel=medium -no-pie)
endif()
