cmake_minimum_required(VERSION 3.20)
project(zynq_tcp_bench LANGUAGES CXX)

set(FW_BUILD "/fw-build" CACHE PATH "Directory containing libfw.a and CMakeCache.txt")
set(FW_INCLUDE "/fw-include" CACHE PATH "Public headers from the matching FW source")
load_cache("${FW_BUILD}" READ_WITH_PREFIX original_ etl_SOURCE_DIR FMT_SOURCE_DIR pugixml_SOURCE_DIR)
find_path(ETL_INCLUDE etl/string.h
    PATHS "/fw-etl" "${original_etl_SOURCE_DIR}/include"
    NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)

find_path(FMT_INCLUDE fmt/core.h PATHS "/fw-fmt" "${original_FMT_SOURCE_DIR}/include"
    NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)
find_path(PUGI_INCLUDE pugixml.hpp PATHS "/fw-pugi" "${original_pugixml_SOURCE_DIR}/src"
    NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)
find_file(FMT_LIB libfmt.a PATHS "${FW_BUILD}/third_party/fmt"
    NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)
find_file(PUGI_LIB libpugixml.a PATHS "${FW_BUILD}/third_party/pugixml"
    NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)
find_package(Threads REQUIRED)

add_executable(app src/main.cpp)
set_target_properties(app PROPERTIES OUTPUT_NAME app.elf)
target_compile_features(app PRIVATE cxx_std_17)
target_include_directories(app PRIVATE "${FW_INCLUDE}" "${ETL_INCLUDE}" "${FMT_INCLUDE}" "${PUGI_INCLUDE}")
target_compile_definitions(app PRIVATE ETL_USE_ASSERT_FUNCTION ETL_NO_STL ETL_FORCE_STD_INITIALIZER_LIST)

# Use the numeric FW settings recorded when this archive was built.
file(STRINGS "${FW_BUILD}/CMakeCache.txt" fw_settings
    REGEX "^FW_[A-Z0-9_]+:STRING=(0[xX][0-9a-fA-F]+|[0-9]+)$")
foreach(setting IN LISTS fw_settings)
    string(REPLACE ":STRING=" "=" definition "${setting}")
    target_compile_definitions(app PRIVATE "${definition}")
endforeach()
load_cache("${FW_BUILD}" READ_WITH_PREFIX original_ FW_POOL_CLEAR_ON_RELEASE)
if(DEFINED original_FW_POOL_CLEAR_ON_RELEASE)
    target_compile_definitions(app PRIVATE FW_POOL_CLEAR_ON_RELEASE=$<BOOL:${original_FW_POOL_CLEAR_ON_RELEASE}>)
endif()

target_link_libraries(app PRIVATE "${FW_BUILD}/libfw.a" "${PUGI_LIB}" "${FMT_LIB}" Threads::Threads)
target_link_options(app PRIVATE -static)
