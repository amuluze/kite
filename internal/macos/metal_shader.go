//go:build darwin && !ios

package macos

// Embedded Metal Shading Language source, compiled at runtime via
// MTLDevice.newLibraryWithSource. No .metallib or external shader compiler is used.
const metalShaderSource = `
#include <metal_stdlib>
using namespace metal;

struct Instance {
    float x, y, w, h;
    float a, b, c, d;
    float tx, ty, u0, v0;
    float u1, v1, rad, bw;
    float cr, cg, cb, alpha;
    float p0, p1, p2, p3;
    float mode, flag, clipFlag, pad;
};

struct TargetInfo {
    float w, h, instBase, pad0;
};

struct VOut {
    float4 pos [[position]];
    float2 local;
    float2 uv;
    uint iid [[flat]];
};

vertex VOut metalVS(uint vid [[vertex_id]], uint iid [[instance_id]],
                    const device Instance *insts [[buffer(0)]],
                    constant TargetInfo &ti [[buffer(1)]]) {
    const float2 corners[6] = {float2(0,0), float2(1,0), float2(0,1), float2(1,0), float2(1,1), float2(0,1)};
    uint k = vid % 6;
    uint globalIdx = uint(ti.instBase + 0.5) + iid;
    Instance in = insts[globalIdx];
    float lx = in.x + corners[k].x * in.w;
    float ly = in.y + corners[k].y * in.h;
    float2 px = float2(in.a * lx + in.c * ly + in.tx, in.b * lx + in.d * ly + in.ty);
    VOut vout;
    vout.pos = float4(px.x / ti.w * 2.0 - 1.0, 1.0 - px.y / ti.h * 2.0, 0.0, 1.0);
    vout.local = float2(lx, ly);
    vout.uv = float2(in.u0 + corners[k].x * (in.u1 - in.u0), in.v0 + corners[k].y * (in.v1 - in.v0));
    vout.iid = globalIdx;
    return vout;
}

static float sdRound(float2 p, float2 b, float r) {
    float rr = min(max(r, 0.0), min(b.x, b.y));
    float2 q = abs(p) - b + rr;
    return length(max(q, float2(0.0))) + min(max(q.x, q.y), 0.0) - rr;
}

fragment float4 fs_solid(VOut in [[stage_in]], const device Instance *insts [[buffer(0)]]) {
    Instance s = insts[in.iid];
    float cov = 0.0;
    if (s.mode < 0.5) {
        float2 center = float2(s.x + s.w * 0.5, s.y + s.h * 0.5);
        float2 halfSz = float2(max(s.w, 0.0), max(s.h, 0.0)) * 0.5;
        float d = sdRound(in.local - center, halfSz, s.rad);
        if (s.bw > 0.0) {
            d = abs(d) - s.bw * 0.5;
        }
        float aa = max(fwidth(d), 0.0001);
        cov = clamp(0.5 - d / aa, 0.0, 1.0);
    } else {
        float2 pa = in.pos.xy - float2(s.p0, s.p1);
        float2 ba = float2(s.p2 - s.p0, s.p3 - s.p1);
        float h = clamp(dot(pa, ba) / max(dot(ba, ba), 0.000001), 0.0, 1.0);
        float d = length(pa - ba * h) - s.bw * 0.5;
        float aa = max(fwidth(d), 0.0001);
        cov = clamp(0.5 - d / aa, 0.0, 1.0);
    }
    float a = s.alpha * cov;
    return float4(float3(s.cr, s.cg, s.cb) * a, a);
}

fragment float4 fs_shadow(VOut in [[stage_in]], const device Instance *insts [[buffer(0)]]) {
    Instance s = insts[in.iid];
    // u0, v0 = shape center in local coords; u1, v1 = shape half extents; p0, p1 = shadow offset; p2 = blur
    float2 lp = in.local - float2(s.u0, s.v0);
    float2 hs = float2(s.u1, s.v1);
    float r = s.rad;
    float dOrig = sdRound(lp, hs, r);
    float aa = max(fwidth(dOrig), 0.0001);
    float sil = clamp(0.5 - dOrig / aa, 0.0, 1.0);
    float dCast = sdRound(lp - float2(s.p0, s.p1), hs, r);
    float blur = max(s.p2, 0.5);
    float shadow = 1.0 - smoothstep(-blur * 0.55, blur * 0.55, dCast);
    // Silhouette is opaque black as in drawShadowOp; shadow is premultiplied shadow color.
    float outerA = shadow * (1.0 - sil) * s.alpha;
    float outA = clamp(sil + outerA, 0.0, 1.0);
    return float4(float3(s.cr, s.cg, s.cb) * outerA, outA);
}

fragment float4 fs_tex(VOut in [[stage_in]],
                       const device Instance *insts [[buffer(0)]],
                       texture2d<float> tex [[texture(0)]],
                       sampler samp [[sampler(0)]]) {
    Instance s = insts[in.iid];
    int mode = int(s.mode + 0.5);
    if (mode == 2) {
        float m = tex.sample(samp, in.uv).r;
        float a = s.alpha * m;
        return float4(float3(s.cr, s.cg, s.cb) * a, a);
    }
    if (mode == 4) {
        float2 axis = float2(s.p2, s.p3);
        float2 center = float2(s.x + s.w * 0.5, s.y + s.h * 0.5);
        float2 startLocal = float2(s.p0, s.p1);
        float2 rel = (in.local - center) - startLocal;
        float denom = max(dot(axis, axis), 0.000001);
        float t = dot(rel, axis) / denom;
        float4 c = tex.sample(samp, float2(clamp(t, 0.0, 1.0), 0.5));
        float cov = 1.0;
        if (s.rad > 0.0) {
            float d = sdRound(in.local - center, float2(s.w, s.h) * 0.5, s.rad);
            cov = clamp(0.5 - d / max(fwidth(d), 0.0001), 0.0, 1.0);
        }
        return c * (s.alpha * cov);
    }
    // mode 3 (image / colored text / path texture) and mode 6 (layer composite)
    float4 c = tex.sample(samp, in.uv);
    float cov = 1.0;
    if (s.rad > 0.0) {
        float2 center = float2(s.x + s.w * 0.5, s.y + s.h * 0.5);
        float d = sdRound(in.local - center, float2(s.w, s.h) * 0.5, s.rad);
        cov = clamp(0.5 - d / max(fwidth(d), 0.0001), 0.0, 1.0);
    }
    return c * (s.alpha * cov);
}
`

type gpuInstance struct {
	X, Y, W, H                float32
	A, B, C, D                float32
	TX, TY, U0, V0            float32
	U1, V1, Rad, BW           float32
	R, G, Bl, Alpha           float32
	P0, P1, P2, P3            float32
	Mode, Flag, ClipFlag, Pad float32
}
