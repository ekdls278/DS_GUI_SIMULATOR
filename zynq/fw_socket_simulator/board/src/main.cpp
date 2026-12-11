#include <chrono>
#include <cinttypes>
#include <cstdio>
#include <cstring>
#include <exception>
#include <memory>
#include <utility>

#include "fw/ipc_node.hpp"
#include "fw/manager.hpp"
#include "fw/shutdown_signal.hpp"

namespace
{
constexpr std::uint32_t begin_frame = 0x424E4301U;
constexpr std::uint32_t data_frame  = 0x424E4302U;
constexpr std::uint32_t end_frame   = 0x424E4303U;

struct Frame
{
    std::uint32_t kind;
    std::uint64_t run;
    std::uint32_t size;
};

Frame read_frame(const fw::MessageHandle& message)
{
    Frame frame{};
    const auto* p = message->buffer;
    // The FW envelope (magic and length) is always little endian. The
    // reserved benchmark fields may use either order, identified by kind.
    std::memcpy(&frame.kind, p + 4, sizeof(frame.kind));
    std::memcpy(&frame.run, p + 8, sizeof(frame.run));
    if (frame.kind != begin_frame && frame.kind != data_frame && frame.kind != end_frame)
    {
        frame.kind = __builtin_bswap32(frame.kind);
        frame.run = __builtin_bswap64(frame.run);
    }
    frame.size = fw::IpcHeader(p).PayloadSize();
    return frame;
}

class StageStats
{
public:
    void record(const char* name, Frame frame, bool accepted)
    {
        if (frame.kind == begin_frame)
        {
            count_ = bytes_ = rejected_ = 0;
            start_ = Clock::now();
            run_ = frame.run;
        }
        if (frame.run != run_) { return; }
        if (!accepted) { ++rejected_; }
        if (frame.kind == data_frame) { ++count_; bytes_ += frame.size; }
        if (frame.kind == end_frame)
        {
            const double seconds = std::chrono::duration<double>(Clock::now() - start_).count();
            std::printf("%s run=%" PRIu64 " data=%" PRIu64 " rejected=%" PRIu64
                        " payload_Mbps=%.2f\n", name, run_, count_, rejected_,
                        seconds > 0 ? bytes_ * 8.0 / seconds / 1e6 : 0);
            std::fflush(stdout);
        }
    }
private:
    using Clock = std::chrono::steady_clock;
    Clock::time_point start_{};
    std::uint64_t run_{}, count_{}, bytes_{}, rejected_{};
};

class InputRoute final : public fw::IpcRouteHandler
{
    void OnRoute(fw::MessageHandle message) override
    {
        const Frame frame = read_frame(message);
        const bool payload = (frame.kind == begin_frame || frame.kind == data_frame) && frame.size > 0 && frame.size <= fw::kMaxIpcPayloadSize;
        const bool finish = frame.kind == end_frame && frame.size == 8;
        if (!payload && !finish)
        {
            return;
        }
        const bool accepted = fw::Manager::Instance().TaskSend(target_, message);
        stats_.record("C_RX_to_task", frame, accepted);
    }
    const fw::TaskName target_{"Forward"};
    StageStats stats_;
};

class Forward final : public fw::Task
{
public:
    Forward() : fw::Task("Forward") {}
    ~Forward() override
    {
        Stop();
        fw::Manager::Instance().UnregisterTask(*this);
    }
private:
    void OnMissionMessage(fw::MessageHandle message) override
    {
        const Frame frame = read_frame(message);
        const bool queued = fw::Manager::Instance().IpcSend(target_, std::move(message));
        stats_.record("C_task_to_IPC", frame, queued);
    }
    const fw::IpcName target_{"ToB"};
    StageStats stats_;
};

class OutboundRoute final : public fw::IpcRouteHandler
{
    void OnRoute(fw::MessageHandle) override {}
};
}

int main(int argc, char** argv)
{
    fw::ShutdownSignal shutdown;
    try
    {
        if (shutdown.Block() != 0 || !fw::Manager::Instance().LoadConfig(argc > 1 ? argv[1] : "relay.xml"))
        {
            std::fprintf(stderr, "Cannot initialize signals or load relay.xml\n");
            return 1;
        }

        // Destruction order stops the incoming IPC before Forward, then the outgoing IPC.
        OutboundRoute discard;
        auto output = std::make_unique<fw::IpcNode>("ToB", discard);
        auto task = std::make_unique<Forward>();
        if (!task->RegisterAndStart()) { std::fprintf(stderr, "Cannot start Forward\n"); return 1; }
        InputRoute route;
        auto input = std::make_unique<fw::IpcNode>("FromA", route);
        if (!input->Start()) { std::fprintf(stderr, "Cannot start FromA\n"); return 1; }
        if (!output->Start()) { std::fprintf(stderr, "Cannot start ToB\n"); return 1; }
        std::puts("Relay started. Wait for CONNECTED on PC B before starting PC A. Ctrl+C to stop.");
        std::fflush(stdout);
        return shutdown.Wait() == 0 ? 0 : 1;
    }
    catch (const std::exception& error)
    {
        std::fprintf(stderr, "%s\n", error.what());
        return 1;
    }
}
