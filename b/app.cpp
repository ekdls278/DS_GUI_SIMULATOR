#include "app.hpp"

#include <array>
#include <cstdint>
#include <cstdio>

#include "fw/ipc_header.hpp"

int RunApp()
{
    static_assert(fw::kIpcHeaderSize == 20U, "Expected COMMON/fw 20-byte header");
    constexpr std::uint32_t payload = 4096;
    std::array<std::uint8_t, fw::kIpcHeaderSize + payload> frame{};
    fw::BuildHeader(frame.data(), payload);
    const fw::IpcHeader header(frame.data());
    if (!fw::ValidateHeader(header) || header.PayloadSize() != payload)
    {
        std::fputs("AFE_FCNT: FW header check failed\n", stderr);
        return 1;
    }
    std::printf("AFE_FCNT: header=%zu payload=%u frame=%zu PASS\n",
                fw::kIpcHeaderSize, static_cast<unsigned>(header.PayloadSize()), frame.size());
    return 0;
}
