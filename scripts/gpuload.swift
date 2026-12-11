// gpuload: keep the default Metal GPU busy with a compute kernel, for
// checking GPU power and temperature keys on macOS.
//
//   swiftc -O -o gpuload scripts/gpuload.swift && ./gpuload SECONDS
//
// SECONDS defaults to 30. Prints the GPU name, then the batches run.
import Metal
import Foundation

let secs = Double(CommandLine.arguments.dropFirst().first ?? "30") ?? 30
let src = """
#include <metal_stdlib>
using namespace metal;
kernel void burn(device float *out [[buffer(0)]], uint id [[thread_position_in_grid]]) {
    float x = float(id) * 0.001;
    for (int i = 0; i < 20000; i++) { x = fma(x, 1.000001, 0.5) ; x = sin(x) * cos(x) + x * 0.999; }
    out[id] = x;
}
"""
let dev = MTLCreateSystemDefaultDevice()!
print("GPU:", dev.name)
let lib = try! dev.makeLibrary(source: src, options: nil)
let pso = try! dev.makeComputePipelineState(function: lib.makeFunction(name: "burn")!)
let n = 1 << 16
let buf = dev.makeBuffer(length: n * 4, options: .storageModeShared)!
let q = dev.makeCommandQueue()!
let end = Date().addingTimeInterval(secs)
var batches = 0
while Date() < end {
    let cb = q.makeCommandBuffer()!
    let enc = cb.makeComputeCommandEncoder()!
    enc.setComputePipelineState(pso)
    enc.setBuffer(buf, offset: 0, index: 0)
    enc.dispatchThreads(MTLSize(width: n, height: 1, depth: 1), threadsPerThreadgroup: MTLSize(width: pso.maxTotalThreadsPerThreadgroup, height: 1, depth: 1))
    enc.endEncoding()
    cb.commit()
    cb.waitUntilCompleted()
    batches += 1
}
print("batches:", batches)
