// The shader of programPicture: each quad covers the pixels whose centres the
// box of its instance holds, and samples the one texture of the pass's bind
// group: a picture, a mask, the coverage of a path or a page of glyphs. There is no sampler: the
// texels are loaded one by one and blended here, so that Metal, lavapipe and
// the model of the tests (model_test.go) sample alike. The instances and their
// attributes are those of geometry.wgsl.

const SHAPE_MASK: u32 = 6u;
const SHAPE_PATH_MASK: u32 = 7u;
const SHAPE_GLYPH: u32 = 8u;

const FILTER_NEAREST: f32 = 0.0;

@group(0) @binding(0) var picture: texture_2d<f32>;

struct Instance {
    @location(0) quad: vec4f,
    @location(1) box: vec4f,
    @location(2) params: vec4f,
    @location(3) top: vec4f,
    @location(5) kind: u32,
}

struct Varying {
    @builtin(position) position: vec4f,
    @location(0) @interpolate(flat) box: vec4f,
    @location(1) @interpolate(flat) params: vec4f,
    @location(2) @interpolate(flat) top: vec4f,
    @location(3) @interpolate(flat) kind: u32,
}

@vertex
fn vertex_main(@builtin(vertex_index) index: u32, instance: Instance) -> Varying {
    // The two triangles of geometry.wgsl.
    let right = ((0x32u >> index) & 1u) == 1u;
    let low = ((0x2cu >> index) & 1u) == 1u;
    var out: Varying;
    out.position = vec4f(
        select(instance.quad.x, instance.quad.z, right),
        select(instance.quad.y, instance.quad.w, low),
        0.0, 1.0);
    out.box = instance.box;
    out.params = instance.params;
    out.top = instance.top;
    out.kind = instance.kind;
    return out;
}

// under is the texel a point lies in, the nearest one for a point off the
// texture.
fn under(at: vec2f) -> vec4f {
    let last = vec2i(textureDimensions(picture)) - 1;
    return textureLoad(picture, clamp(vec2i(floor(at)), vec2i(0), last), 0);
}

// texel_or_clear is a texel, and transparent off the texture.
fn texel_or_clear(at: vec2i) -> vec4f {
    if any(at < vec2i(0)) || any(at >= vec2i(textureDimensions(picture))) {
        return vec4f(0.0);
    }
    return textureLoad(picture, at, 0);
}

// bilinear blends the four texels whose centres surround a point by how near
// it each is. Beyond the texture all is transparent, so its edges fade.
fn bilinear(at: vec2f) -> vec4f {
    let corner = floor(at - 0.5);
    let weight = at - 0.5 - corner;
    let first = vec2i(corner);
    let upper = mix(texel_or_clear(first), texel_or_clear(first + vec2i(1, 0)), weight.x);
    let lower = mix(texel_or_clear(first + vec2i(0, 1)), texel_or_clear(first + vec2i(1, 1)), weight.x);
    return mix(upper, lower, weight.y);
}

@fragment
fn fragment_main(shape: Varying) -> @location(0) vec4f {
    // The centre of the pixel, in pixels from the top left of the target.
    let centre = shape.position.xy;
    if !(all(centre >= shape.box.xy) && all(centre < shape.box.zw)) {
        return vec4f(0.0);
    }
    // From the top left of the box.
    let aside = centre - shape.box.xy;
    switch shape.kind & 0xffu {
        case SHAPE_MASK: {
            return shape.top * under(aside).a;
        }
        case SHAPE_PATH_MASK: {
            return shape.top * under(aside).r;
        }
        case SHAPE_GLYPH: {
            // params are the slot's left, top, width and height. The texel is
            // cut to the slot: those around it are other glyphs'.
            let texel = clamp(vec2i(floor(aside)), vec2i(0), vec2i(shape.params.zw) - 1);
            return shape.top * textureLoad(picture, vec2i(shape.params.xy) + texel, 0).r;
        }
        default: {
            let at = aside * shape.params.xy;
            if shape.params.z == FILTER_NEAREST {
                return under(at);
            }
            return bilinear(at);
        }
    }
}
