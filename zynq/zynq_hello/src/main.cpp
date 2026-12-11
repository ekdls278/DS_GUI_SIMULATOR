#include <array>
#include <cstdint>
#include <iostream>

#include "fw/ipc_header.hpp"

int main()
{
    std::array<std::uint8_t, fw::kIpcHeaderSize> header{};
    fw::BuildHeader(header.data(), 0);
    if (!fw::ValidateHeader(header.data()))
    {
        std::cerr << "FW IPC header check failed\n";
        return 1;
    }

    std::cout << "Hello World from CMake!" << std::endl;
    return 0;
}
