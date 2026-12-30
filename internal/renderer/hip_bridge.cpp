//go:build hip && cgo

#include <hip/hip_runtime_api.h>
#include <hip/hiprtc.h>
#include <cstdio>
#include <cstdlib>
#include <string>
#include <vector>

struct Resources {
    hiprtcProgram program = nullptr;
    hipModule_t module = nullptr;
    void *output = nullptr, *scene = nullptr;
    ~Resources() {
        if (output) (void)hipFree(output);
        if (scene) (void)hipFree(scene);
        if (module) (void)hipModuleUnload(module);
        if (program) (void)hiprtcDestroyProgram(&program);
    }
};

#define CHECK(call) do { auto status = (call); if (status != hipSuccess) { \
    snprintf(message, capacity, "%s: %s", #call, hipGetErrorString(status)); return 1; } } while (0)
#define RTC(call) do { auto status = (call); if (status != HIPRTC_SUCCESS) { \
    snprintf(message, capacity, "%s: %s", #call, hiprtcGetErrorString(status)); return 1; } } while (0)

extern "C" int hipTarget(char *target, int length, char *versions, int versionLength,
                         char *message, int capacity) {
    CHECK(hipSetDevice(0));
    hipDeviceProp_t props{};
    CHECK(hipGetDeviceProperties(&props, 0));
    int runtime, major, minor;
    CHECK(hipRuntimeGetVersion(&runtime));
    RTC(hiprtcVersion(&major, &minor));
    snprintf(target, length, "--offload-arch=%s", props.gcnArchName);
    snprintf(versions, versionLength, "HIP %d HIPRTC %d.%d", runtime, major, minor);
    return 0;
}

extern "C" int compileHIP(const char *source, const char *target, void **output,
                          size_t *length, char *message, int capacity) {
    Resources r;
    const char *options[] = {target};
    RTC(hiprtcCreateProgram(&r.program, source, "raytrace.hip", 0, nullptr, nullptr));
    auto result = hiprtcCompileProgram(r.program, 1, options);
    if (result != HIPRTC_SUCCESS) {
        size_t size = 0;
        hiprtcGetProgramLogSize(r.program, &size);
        std::vector<char> log(size + 1);
        hiprtcGetProgramLog(r.program, log.data());
        snprintf(message, capacity, "HIP compilation: %s %s", hiprtcGetErrorString(result), log.data());
        return 1;
    }
    RTC(hiprtcGetCodeSize(r.program, length));
    *output = malloc(*length);
    if (!*output) {
        snprintf(message, capacity, "HIP kernel allocation failed");
        return 1;
    }
    RTC(hiprtcGetCode(r.program, static_cast<char *>(*output)));
    return 0;
}

extern "C" int renderHIP(const void *code, unsigned char *pixels, int width, int height,
                         int depth, const float *scene, int count, char *message, int capacity) {
    Resources r;
    // cgo calls may execute on different OS threads.
    CHECK(hipSetDevice(0));
    hipFunction_t kernel;
    auto status = hipModuleLoadData(&r.module, code);
    if (status == hipSuccess) status = hipModuleGetFunction(&kernel, r.module, "render");
    if (status != hipSuccess) {
        snprintf(message, capacity, "HIP module load: %s", hipGetErrorString(status));
        return 2; // Retry a rejected cached module once from source.
    }
    size_t bytes = size_t(width) * height * 4;
    size_t sceneBytes = (4 + count * 8) * sizeof(float);
    CHECK(hipMalloc(&r.output, bytes));
    CHECK(hipMalloc(&r.scene, sceneBytes));
    CHECK(hipMemcpy(r.scene, scene, sceneBytes, hipMemcpyHostToDevice));
    void *args[] = {&r.output, &width, &height, &depth, &r.scene, &count};
    CHECK(hipModuleLaunchKernel(kernel, (width+15)/16, (height+15)/16, 1,
                               16, 16, 1, 0, nullptr, args, nullptr));
    CHECK(hipMemcpy(pixels, r.output, bytes, hipMemcpyDeviceToHost));
    return 0;
}
