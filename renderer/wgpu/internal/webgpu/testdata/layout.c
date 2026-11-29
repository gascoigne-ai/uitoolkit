// Prints the size, alignment and offsets of the structs the Go package mirrors,
// and the constants it copies, from the headers of the pinned wgpu-native
// release. `make wgpu-layout` compiles it, sorts the output into layout.txt and
// layout_test.go compares that with the Go types. It lives in testdata so the go
// command does not build it. WGPU_PIN is the tag the release names itself with.
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

#include "webgpu.h"
#include "wgpu.h"

#define STRUCT(name) \
    printf("struct %s %zu %zu\n", #name, sizeof(name), (size_t)_Alignof(name))
#define FIELD(name, field) \
    printf("field %s %s %zu %zu\n", #name, #field, offsetof(name, field), sizeof(((name *)0)->field))
#define TYPE(name) \
    printf("type %s %zu %zu\n", #name, sizeof(name), (size_t)_Alignof(name))
#define VALUE(name) \
    printf("enum %s %llu\n", #name, (unsigned long long)(name))

int main(void) {
    printf("version %s\n", WGPU_PIN);

    TYPE(WGPUBool);
    TYPE(WGPUFlags);
    TYPE(WGPUFuture);
    TYPE(WGPUInstance);
    TYPE(WGPUAdapter);
    TYPE(WGPUDevice);
    TYPE(WGPUQueue);
    TYPE(WGPUTexture);
    TYPE(WGPUTextureView);
    TYPE(WGPUBuffer);
    TYPE(WGPUCommandEncoder);
    TYPE(WGPUCommandBuffer);
    TYPE(WGPURenderPassEncoder);
    TYPE(WGPUSurface);
    TYPE(WGPUShaderModule);
    TYPE(WGPURenderPipeline);
    TYPE(WGPUBindGroup);
    TYPE(WGPUBindGroupLayout);
    TYPE(WGPUPipelineLayout);

    STRUCT(WGPUStringView);
    FIELD(WGPUStringView, data);
    FIELD(WGPUStringView, length);

    STRUCT(WGPUChainedStruct);
    FIELD(WGPUChainedStruct, next);
    FIELD(WGPUChainedStruct, sType);

    STRUCT(WGPUNativeDisplayHandle);
    FIELD(WGPUNativeDisplayHandle, type);
    FIELD(WGPUNativeDisplayHandle, data);

    STRUCT(WGPUInstanceExtras);
    FIELD(WGPUInstanceExtras, chain);
    FIELD(WGPUInstanceExtras, backends);
    FIELD(WGPUInstanceExtras, flags);
    FIELD(WGPUInstanceExtras, dx12ShaderCompiler);
    FIELD(WGPUInstanceExtras, gles3MinorVersion);
    FIELD(WGPUInstanceExtras, glFenceBehaviour);
    FIELD(WGPUInstanceExtras, dxcPath);
    FIELD(WGPUInstanceExtras, dxcMaxShaderModel);
    FIELD(WGPUInstanceExtras, dx12PresentationSystem);
    FIELD(WGPUInstanceExtras, budgetForDeviceCreation);
    FIELD(WGPUInstanceExtras, budgetForDeviceLoss);
    FIELD(WGPUInstanceExtras, displayHandle);

    STRUCT(WGPUInstanceDescriptor);
    FIELD(WGPUInstanceDescriptor, nextInChain);
    FIELD(WGPUInstanceDescriptor, requiredFeatureCount);
    FIELD(WGPUInstanceDescriptor, requiredFeatures);
    FIELD(WGPUInstanceDescriptor, requiredLimits);

    STRUCT(WGPURequestAdapterOptions);
    FIELD(WGPURequestAdapterOptions, nextInChain);
    FIELD(WGPURequestAdapterOptions, featureLevel);
    FIELD(WGPURequestAdapterOptions, powerPreference);
    FIELD(WGPURequestAdapterOptions, forceFallbackAdapter);
    FIELD(WGPURequestAdapterOptions, backendType);
    FIELD(WGPURequestAdapterOptions, compatibleSurface);

    STRUCT(WGPURequestAdapterCallbackInfo);
    FIELD(WGPURequestAdapterCallbackInfo, nextInChain);
    FIELD(WGPURequestAdapterCallbackInfo, mode);
    FIELD(WGPURequestAdapterCallbackInfo, callback);
    FIELD(WGPURequestAdapterCallbackInfo, userdata1);
    FIELD(WGPURequestAdapterCallbackInfo, userdata2);

    STRUCT(WGPURequestDeviceCallbackInfo);
    FIELD(WGPURequestDeviceCallbackInfo, nextInChain);
    FIELD(WGPURequestDeviceCallbackInfo, mode);
    FIELD(WGPURequestDeviceCallbackInfo, callback);
    FIELD(WGPURequestDeviceCallbackInfo, userdata1);
    FIELD(WGPURequestDeviceCallbackInfo, userdata2);

    STRUCT(WGPUDeviceLostCallbackInfo);
    FIELD(WGPUDeviceLostCallbackInfo, nextInChain);
    FIELD(WGPUDeviceLostCallbackInfo, mode);
    FIELD(WGPUDeviceLostCallbackInfo, callback);
    FIELD(WGPUDeviceLostCallbackInfo, userdata1);
    FIELD(WGPUDeviceLostCallbackInfo, userdata2);

    STRUCT(WGPUUncapturedErrorCallbackInfo);
    FIELD(WGPUUncapturedErrorCallbackInfo, nextInChain);
    FIELD(WGPUUncapturedErrorCallbackInfo, callback);
    FIELD(WGPUUncapturedErrorCallbackInfo, userdata1);
    FIELD(WGPUUncapturedErrorCallbackInfo, userdata2);

    STRUCT(WGPUBufferMapCallbackInfo);
    FIELD(WGPUBufferMapCallbackInfo, nextInChain);
    FIELD(WGPUBufferMapCallbackInfo, mode);
    FIELD(WGPUBufferMapCallbackInfo, callback);
    FIELD(WGPUBufferMapCallbackInfo, userdata1);
    FIELD(WGPUBufferMapCallbackInfo, userdata2);

    STRUCT(WGPUQueueWorkDoneCallbackInfo);
    FIELD(WGPUQueueWorkDoneCallbackInfo, nextInChain);
    FIELD(WGPUQueueWorkDoneCallbackInfo, mode);
    FIELD(WGPUQueueWorkDoneCallbackInfo, callback);
    FIELD(WGPUQueueWorkDoneCallbackInfo, userdata1);
    FIELD(WGPUQueueWorkDoneCallbackInfo, userdata2);

    STRUCT(WGPUPopErrorScopeCallbackInfo);
    FIELD(WGPUPopErrorScopeCallbackInfo, nextInChain);
    FIELD(WGPUPopErrorScopeCallbackInfo, mode);
    FIELD(WGPUPopErrorScopeCallbackInfo, callback);
    FIELD(WGPUPopErrorScopeCallbackInfo, userdata1);
    FIELD(WGPUPopErrorScopeCallbackInfo, userdata2);

    STRUCT(WGPUQueueDescriptor);
    FIELD(WGPUQueueDescriptor, nextInChain);
    FIELD(WGPUQueueDescriptor, label);

    STRUCT(WGPUDeviceDescriptor);
    FIELD(WGPUDeviceDescriptor, nextInChain);
    FIELD(WGPUDeviceDescriptor, label);
    FIELD(WGPUDeviceDescriptor, requiredFeatureCount);
    FIELD(WGPUDeviceDescriptor, requiredFeatures);
    FIELD(WGPUDeviceDescriptor, requiredLimits);
    FIELD(WGPUDeviceDescriptor, defaultQueue);
    FIELD(WGPUDeviceDescriptor, deviceLostCallbackInfo);
    FIELD(WGPUDeviceDescriptor, uncapturedErrorCallbackInfo);

    STRUCT(WGPUAdapterInfo);
    FIELD(WGPUAdapterInfo, nextInChain);
    FIELD(WGPUAdapterInfo, vendor);
    FIELD(WGPUAdapterInfo, architecture);
    FIELD(WGPUAdapterInfo, device);
    FIELD(WGPUAdapterInfo, description);
    FIELD(WGPUAdapterInfo, backendType);
    FIELD(WGPUAdapterInfo, adapterType);
    FIELD(WGPUAdapterInfo, vendorID);
    FIELD(WGPUAdapterInfo, deviceID);
    FIELD(WGPUAdapterInfo, subgroupMinSize);
    FIELD(WGPUAdapterInfo, subgroupMaxSize);

    STRUCT(WGPUExtent3D);
    FIELD(WGPUExtent3D, width);
    FIELD(WGPUExtent3D, height);
    FIELD(WGPUExtent3D, depthOrArrayLayers);

    STRUCT(WGPUOrigin3D);
    FIELD(WGPUOrigin3D, x);
    FIELD(WGPUOrigin3D, y);
    FIELD(WGPUOrigin3D, z);

    STRUCT(WGPUColor);
    FIELD(WGPUColor, r);
    FIELD(WGPUColor, g);
    FIELD(WGPUColor, b);
    FIELD(WGPUColor, a);

    STRUCT(WGPUTextureDescriptor);
    FIELD(WGPUTextureDescriptor, nextInChain);
    FIELD(WGPUTextureDescriptor, label);
    FIELD(WGPUTextureDescriptor, usage);
    FIELD(WGPUTextureDescriptor, dimension);
    FIELD(WGPUTextureDescriptor, size);
    FIELD(WGPUTextureDescriptor, format);
    FIELD(WGPUTextureDescriptor, mipLevelCount);
    FIELD(WGPUTextureDescriptor, sampleCount);
    FIELD(WGPUTextureDescriptor, viewFormatCount);
    FIELD(WGPUTextureDescriptor, viewFormats);

    STRUCT(WGPUBufferDescriptor);
    FIELD(WGPUBufferDescriptor, nextInChain);
    FIELD(WGPUBufferDescriptor, label);
    FIELD(WGPUBufferDescriptor, usage);
    FIELD(WGPUBufferDescriptor, size);
    FIELD(WGPUBufferDescriptor, mappedAtCreation);

    STRUCT(WGPURenderPassColorAttachment);
    FIELD(WGPURenderPassColorAttachment, nextInChain);
    FIELD(WGPURenderPassColorAttachment, view);
    FIELD(WGPURenderPassColorAttachment, depthSlice);
    FIELD(WGPURenderPassColorAttachment, resolveTarget);
    FIELD(WGPURenderPassColorAttachment, loadOp);
    FIELD(WGPURenderPassColorAttachment, storeOp);
    FIELD(WGPURenderPassColorAttachment, clearValue);

    STRUCT(WGPURenderPassDescriptor);
    FIELD(WGPURenderPassDescriptor, nextInChain);
    FIELD(WGPURenderPassDescriptor, label);
    FIELD(WGPURenderPassDescriptor, colorAttachmentCount);
    FIELD(WGPURenderPassDescriptor, colorAttachments);
    FIELD(WGPURenderPassDescriptor, depthStencilAttachment);
    FIELD(WGPURenderPassDescriptor, occlusionQuerySet);
    FIELD(WGPURenderPassDescriptor, timestampWrites);

    STRUCT(WGPUTexelCopyBufferLayout);
    FIELD(WGPUTexelCopyBufferLayout, offset);
    FIELD(WGPUTexelCopyBufferLayout, bytesPerRow);
    FIELD(WGPUTexelCopyBufferLayout, rowsPerImage);

    STRUCT(WGPUTexelCopyBufferInfo);
    FIELD(WGPUTexelCopyBufferInfo, layout);
    FIELD(WGPUTexelCopyBufferInfo, buffer);

    STRUCT(WGPUTexelCopyTextureInfo);
    FIELD(WGPUTexelCopyTextureInfo, texture);
    FIELD(WGPUTexelCopyTextureInfo, mipLevel);
    FIELD(WGPUTexelCopyTextureInfo, origin);
    FIELD(WGPUTexelCopyTextureInfo, aspect);

    STRUCT(WGPUShaderModuleDescriptor);
    FIELD(WGPUShaderModuleDescriptor, nextInChain);
    FIELD(WGPUShaderModuleDescriptor, label);

    STRUCT(WGPUShaderSourceWGSL);
    FIELD(WGPUShaderSourceWGSL, chain);
    FIELD(WGPUShaderSourceWGSL, code);

    STRUCT(WGPURenderPipelineDescriptor);
    FIELD(WGPURenderPipelineDescriptor, nextInChain);
    FIELD(WGPURenderPipelineDescriptor, label);
    FIELD(WGPURenderPipelineDescriptor, layout);
    FIELD(WGPURenderPipelineDescriptor, vertex);
    FIELD(WGPURenderPipelineDescriptor, primitive);
    FIELD(WGPURenderPipelineDescriptor, depthStencil);
    FIELD(WGPURenderPipelineDescriptor, multisample);
    FIELD(WGPURenderPipelineDescriptor, fragment);

    STRUCT(WGPUVertexState);
    FIELD(WGPUVertexState, nextInChain);
    FIELD(WGPUVertexState, module);
    FIELD(WGPUVertexState, entryPoint);
    FIELD(WGPUVertexState, constantCount);
    FIELD(WGPUVertexState, constants);
    FIELD(WGPUVertexState, bufferCount);
    FIELD(WGPUVertexState, buffers);

    STRUCT(WGPUVertexBufferLayout);
    FIELD(WGPUVertexBufferLayout, nextInChain);
    FIELD(WGPUVertexBufferLayout, stepMode);
    FIELD(WGPUVertexBufferLayout, arrayStride);
    FIELD(WGPUVertexBufferLayout, attributeCount);
    FIELD(WGPUVertexBufferLayout, attributes);

    STRUCT(WGPUVertexAttribute);
    FIELD(WGPUVertexAttribute, nextInChain);
    FIELD(WGPUVertexAttribute, format);
    FIELD(WGPUVertexAttribute, offset);
    FIELD(WGPUVertexAttribute, shaderLocation);

    STRUCT(WGPUPrimitiveState);
    FIELD(WGPUPrimitiveState, nextInChain);
    FIELD(WGPUPrimitiveState, topology);
    FIELD(WGPUPrimitiveState, stripIndexFormat);
    FIELD(WGPUPrimitiveState, frontFace);
    FIELD(WGPUPrimitiveState, cullMode);
    FIELD(WGPUPrimitiveState, unclippedDepth);

    STRUCT(WGPUMultisampleState);
    FIELD(WGPUMultisampleState, nextInChain);
    FIELD(WGPUMultisampleState, count);
    FIELD(WGPUMultisampleState, mask);
    FIELD(WGPUMultisampleState, alphaToCoverageEnabled);

    STRUCT(WGPUDepthStencilState);
    FIELD(WGPUDepthStencilState, nextInChain);
    FIELD(WGPUDepthStencilState, format);
    FIELD(WGPUDepthStencilState, depthWriteEnabled);
    FIELD(WGPUDepthStencilState, depthCompare);
    FIELD(WGPUDepthStencilState, stencilFront);
    FIELD(WGPUDepthStencilState, stencilBack);
    FIELD(WGPUDepthStencilState, stencilReadMask);
    FIELD(WGPUDepthStencilState, stencilWriteMask);
    FIELD(WGPUDepthStencilState, depthBias);
    FIELD(WGPUDepthStencilState, depthBiasSlopeScale);
    FIELD(WGPUDepthStencilState, depthBiasClamp);

    STRUCT(WGPUStencilFaceState);
    FIELD(WGPUStencilFaceState, compare);
    FIELD(WGPUStencilFaceState, failOp);
    FIELD(WGPUStencilFaceState, depthFailOp);
    FIELD(WGPUStencilFaceState, passOp);

    STRUCT(WGPUFragmentState);
    FIELD(WGPUFragmentState, nextInChain);
    FIELD(WGPUFragmentState, module);
    FIELD(WGPUFragmentState, entryPoint);
    FIELD(WGPUFragmentState, constantCount);
    FIELD(WGPUFragmentState, constants);
    FIELD(WGPUFragmentState, targetCount);
    FIELD(WGPUFragmentState, targets);

    STRUCT(WGPUColorTargetState);
    FIELD(WGPUColorTargetState, nextInChain);
    FIELD(WGPUColorTargetState, format);
    FIELD(WGPUColorTargetState, blend);
    FIELD(WGPUColorTargetState, writeMask);

    STRUCT(WGPUBlendState);
    FIELD(WGPUBlendState, color);
    FIELD(WGPUBlendState, alpha);

    STRUCT(WGPUBlendComponent);
    FIELD(WGPUBlendComponent, operation);
    FIELD(WGPUBlendComponent, srcFactor);
    FIELD(WGPUBlendComponent, dstFactor);

    STRUCT(WGPUBindGroupLayoutDescriptor);
    FIELD(WGPUBindGroupLayoutDescriptor, nextInChain);
    FIELD(WGPUBindGroupLayoutDescriptor, label);
    FIELD(WGPUBindGroupLayoutDescriptor, entryCount);
    FIELD(WGPUBindGroupLayoutDescriptor, entries);

    STRUCT(WGPUBindGroupLayoutEntry);
    FIELD(WGPUBindGroupLayoutEntry, nextInChain);
    FIELD(WGPUBindGroupLayoutEntry, binding);
    FIELD(WGPUBindGroupLayoutEntry, visibility);
    FIELD(WGPUBindGroupLayoutEntry, bindingArraySize);
    FIELD(WGPUBindGroupLayoutEntry, buffer);
    FIELD(WGPUBindGroupLayoutEntry, sampler);
    FIELD(WGPUBindGroupLayoutEntry, texture);
    FIELD(WGPUBindGroupLayoutEntry, storageTexture);

    STRUCT(WGPUBufferBindingLayout);
    FIELD(WGPUBufferBindingLayout, nextInChain);
    FIELD(WGPUBufferBindingLayout, type);
    FIELD(WGPUBufferBindingLayout, hasDynamicOffset);
    FIELD(WGPUBufferBindingLayout, minBindingSize);

    STRUCT(WGPUSamplerBindingLayout);
    FIELD(WGPUSamplerBindingLayout, nextInChain);
    FIELD(WGPUSamplerBindingLayout, type);

    STRUCT(WGPUTextureBindingLayout);
    FIELD(WGPUTextureBindingLayout, nextInChain);
    FIELD(WGPUTextureBindingLayout, sampleType);
    FIELD(WGPUTextureBindingLayout, viewDimension);
    FIELD(WGPUTextureBindingLayout, multisampled);

    STRUCT(WGPUStorageTextureBindingLayout);
    FIELD(WGPUStorageTextureBindingLayout, nextInChain);
    FIELD(WGPUStorageTextureBindingLayout, access);
    FIELD(WGPUStorageTextureBindingLayout, format);
    FIELD(WGPUStorageTextureBindingLayout, viewDimension);

    STRUCT(WGPUPipelineLayoutDescriptor);
    FIELD(WGPUPipelineLayoutDescriptor, nextInChain);
    FIELD(WGPUPipelineLayoutDescriptor, label);
    FIELD(WGPUPipelineLayoutDescriptor, bindGroupLayoutCount);
    FIELD(WGPUPipelineLayoutDescriptor, bindGroupLayouts);
    FIELD(WGPUPipelineLayoutDescriptor, immediateSize);

    STRUCT(WGPUBindGroupDescriptor);
    FIELD(WGPUBindGroupDescriptor, nextInChain);
    FIELD(WGPUBindGroupDescriptor, label);
    FIELD(WGPUBindGroupDescriptor, layout);
    FIELD(WGPUBindGroupDescriptor, entryCount);
    FIELD(WGPUBindGroupDescriptor, entries);

    STRUCT(WGPUBindGroupEntry);
    FIELD(WGPUBindGroupEntry, nextInChain);
    FIELD(WGPUBindGroupEntry, binding);
    FIELD(WGPUBindGroupEntry, buffer);
    FIELD(WGPUBindGroupEntry, offset);
    FIELD(WGPUBindGroupEntry, size);
    FIELD(WGPUBindGroupEntry, sampler);
    FIELD(WGPUBindGroupEntry, textureView);

    STRUCT(WGPUSurfaceDescriptor);
    FIELD(WGPUSurfaceDescriptor, nextInChain);
    FIELD(WGPUSurfaceDescriptor, label);

    STRUCT(WGPUSurfaceSourceXlibWindow);
    FIELD(WGPUSurfaceSourceXlibWindow, chain);
    FIELD(WGPUSurfaceSourceXlibWindow, display);
    FIELD(WGPUSurfaceSourceXlibWindow, window);

    STRUCT(WGPUSurfaceSourceMetalLayer);
    FIELD(WGPUSurfaceSourceMetalLayer, chain);
    FIELD(WGPUSurfaceSourceMetalLayer, layer);

    STRUCT(WGPUSurfaceCapabilities);
    FIELD(WGPUSurfaceCapabilities, nextInChain);
    FIELD(WGPUSurfaceCapabilities, usages);
    FIELD(WGPUSurfaceCapabilities, formatCount);
    FIELD(WGPUSurfaceCapabilities, formats);
    FIELD(WGPUSurfaceCapabilities, presentModeCount);
    FIELD(WGPUSurfaceCapabilities, presentModes);
    FIELD(WGPUSurfaceCapabilities, alphaModeCount);
    FIELD(WGPUSurfaceCapabilities, alphaModes);

    STRUCT(WGPUSurfaceConfiguration);
    FIELD(WGPUSurfaceConfiguration, nextInChain);
    FIELD(WGPUSurfaceConfiguration, device);
    FIELD(WGPUSurfaceConfiguration, format);
    FIELD(WGPUSurfaceConfiguration, usage);
    FIELD(WGPUSurfaceConfiguration, width);
    FIELD(WGPUSurfaceConfiguration, height);
    FIELD(WGPUSurfaceConfiguration, viewFormatCount);
    FIELD(WGPUSurfaceConfiguration, viewFormats);
    FIELD(WGPUSurfaceConfiguration, alphaMode);
    FIELD(WGPUSurfaceConfiguration, presentMode);

    STRUCT(WGPUSurfaceTexture);
    FIELD(WGPUSurfaceTexture, nextInChain);
    FIELD(WGPUSurfaceTexture, texture);
    FIELD(WGPUSurfaceTexture, status);

    STRUCT(WGPUTextureViewDescriptor);
    FIELD(WGPUTextureViewDescriptor, nextInChain);
    FIELD(WGPUTextureViewDescriptor, label);
    FIELD(WGPUTextureViewDescriptor, format);
    FIELD(WGPUTextureViewDescriptor, dimension);
    FIELD(WGPUTextureViewDescriptor, baseMipLevel);
    FIELD(WGPUTextureViewDescriptor, mipLevelCount);
    FIELD(WGPUTextureViewDescriptor, baseArrayLayer);
    FIELD(WGPUTextureViewDescriptor, arrayLayerCount);
    FIELD(WGPUTextureViewDescriptor, aspect);
    FIELD(WGPUTextureViewDescriptor, usage);

    VALUE(WGPU_DEPTH_SLICE_UNDEFINED);
    VALUE(WGPUAdapterType_CPU);
    VALUE(WGPUAdapterType_DiscreteGPU);
    VALUE(WGPUAdapterType_IntegratedGPU);
    VALUE(WGPUAdapterType_Unknown);
    VALUE(WGPUBackendType_Metal);
    VALUE(WGPUBackendType_Undefined);
    VALUE(WGPUBackendType_Vulkan);
    VALUE(WGPUBufferUsage_CopyDst);
    VALUE(WGPUBufferUsage_MapRead);
    VALUE(WGPUCallbackMode_AllowProcessEvents);
    VALUE(WGPUErrorType_Validation);
    VALUE(WGPUErrorType_NoError);
    VALUE(WGPUErrorFilter_Validation);
    VALUE(WGPUErrorFilter_OutOfMemory);
    VALUE(WGPUPopErrorScopeStatus_Success);
    VALUE(WGPUFeatureLevel_Core);
    VALUE(WGPUInstanceBackend_All);
    VALUE(WGPUInstanceBackend_Metal);
    VALUE(WGPUInstanceBackend_Vulkan);
    VALUE(WGPULoadOp_Clear);
    VALUE(WGPUMapAsyncStatus_Success);
    VALUE(WGPUMapMode_Read);
    VALUE(WGPUQueueWorkDoneStatus_Success);
    VALUE(WGPURequestAdapterStatus_Success);
    VALUE(WGPURequestDeviceStatus_Success);
    VALUE(WGPUSType_InstanceExtras);
    VALUE(WGPUStatus_Success);
    VALUE(WGPUStoreOp_Store);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_Error);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_Lost);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_Occluded);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_Outdated);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_SuccessOptimal);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_SuccessSuboptimal);
    VALUE(WGPUSurfaceGetCurrentTextureStatus_Timeout);
    VALUE(WGPUTextureAspect_All);
    VALUE(WGPUTextureDimension_2D);
    VALUE(WGPUTextureFormat_RGBA8Unorm);
    VALUE(WGPUTextureUsage_CopySrc);
    VALUE(WGPUTextureUsage_RenderAttachment);
    VALUE(WGPUBlendFactor_One);
    VALUE(WGPUBlendFactor_OneMinusSrcAlpha);
    VALUE(WGPUBlendOperation_Add);
    VALUE(WGPUBufferUsage_Vertex);
    VALUE(WGPUColorWriteMask_All);
    VALUE(WGPUCompareFunction_Always);
    VALUE(WGPUCullMode_None);
    VALUE(WGPUFrontFace_CCW);
    VALUE(WGPULoadOp_Load);
    VALUE(WGPUOptionalBool_False);
    VALUE(WGPUPrimitiveTopology_TriangleList);
    VALUE(WGPUSType_ShaderSourceWGSL);
    VALUE(WGPUTextureFormat_BGRA8Unorm);
    VALUE(WGPUTextureFormat_BGRA8UnormSrgb);
    VALUE(WGPUTextureFormat_Depth24Plus);
    VALUE(WGPUTextureFormat_Depth32Float);
    VALUE(WGPUTextureFormat_RGBA8UnormSrgb);
    VALUE(WGPUVertexFormat_Float32x4);
    VALUE(WGPUVertexFormat_Uint32);
    VALUE(WGPUVertexFormat_Unorm8x4);
    VALUE(WGPUVertexStepMode_Instance);
    VALUE(WGPUShaderStage_Fragment);
    VALUE(WGPUTextureFormat_R8Unorm);
    VALUE(WGPUTextureSampleType_Float);
    VALUE(WGPUTextureUsage_CopyDst);
    VALUE(WGPUTextureUsage_TextureBinding);
    VALUE(WGPUTextureViewDimension_2D);
    VALUE(WGPU_ARRAY_LAYER_COUNT_UNDEFINED);
    VALUE(WGPU_MIP_LEVEL_COUNT_UNDEFINED);
    VALUE(WGPUCompositeAlphaMode_Auto);
    VALUE(WGPUCompositeAlphaMode_Opaque);
    VALUE(WGPUPresentMode_Fifo);
    VALUE(WGPUSType_SurfaceSourceMetalLayer);
    VALUE(WGPUSType_SurfaceSourceXlibWindow);
    return 0;
}
