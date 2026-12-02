// The shapes of the canvas, one instance each. A square shape or a line does
// not cover a pixel by its area inside it but as the reference renderer covers
// it: by tests at its sample points, with its 8-bit steps (aaRule in
// instance.go says which). A rounded shape covers a pixel by the signed
// distance of its centre from the outline. model_test.go repeats this file in
// Go; the two change together.

const SHAPE_FRAME: u32 = 1u;
const SHAPE_LINE: u32 = 2u;
const SHAPE_RING: u32 = 4u;

const AA_VECTOR_8: u32 = 1u;
const AA_TRIANGLES_4: u32 = 2u;
const AA_SDF: u32 = 3u;

const CORNER_TOP_LEFT: u32 = 1u;
const CORNER_TOP_RIGHT: u32 = 2u;
const CORNER_BOTTOM_RIGHT: u32 = 4u;
const CORNER_BOTTOM_LEFT: u32 = 8u;

// SUBPIXELS are the steps of a pixel the corners of a line are snapped to.
const SUBPIXELS: f32 = 256.0;

struct Instance {
    @location(0) quad: vec4f,
    @location(1) box: vec4f,
    @location(2) params: vec4f,
    @location(3) top: vec4f,
    @location(4) bottom: vec4f,
    @location(5) kind: u32,
}

struct Varying {
    @builtin(position) position: vec4f,
    @location(0) @interpolate(flat) box: vec4f,
    @location(1) @interpolate(flat) params: vec4f,
    @location(2) @interpolate(flat) top: vec4f,
    @location(3) @interpolate(flat) bottom: vec4f,
    @location(4) @interpolate(flat) kind: u32,
}

@vertex
fn vertex_main(@builtin(vertex_index) index: u32, instance: Instance) -> Varying {
    // Two triangles: the bits of each number say which of the six vertices lie
    // on the right and at the bottom.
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
    out.bottom = instance.bottom;
    out.kind = instance.kind;
    return out;
}

// color_at is the color at a height: top, or the gradient down the box.
fn color_at(shape: Varying, height: f32) -> vec4f {
    if (shape.kind >> 24u) == 0u {
        return shape.top;
    }
    let t = clamp((height - shape.box.y) / max(shape.box.w - shape.box.y, 1.0), 0.0, 1.0);
    return shape.top + (shape.bottom - shape.top) * t;
}

// within takes the left and top edges of the rectangle as inside, the right
// and bottom ones as outside.
fn within(spot: vec2f, low: vec2f, high: vec2f) -> bool {
    return all(spot >= low) && all(spot < high);
}

// edge_keeps reports whether spot is on the inner side of the edge from first to second of
// a shape that runs clockwise on the screen; a point on the edge is inside on a
// top or a left edge only. All three are whole 256ths of a pixel. The sign must
// be exact near the edge, where the two products of a float would cancel into
// noise: integers give it, and they wrap, so far from the edge, where the
// result does not fit them, the sign of the float is taken.
fn edge_keeps(first: vec2f, second: vec2f, spot: vec2f) -> bool {
    let start = vec2i(first * SUBPIXELS);
    let along = vec2i(second * SUBPIXELS) - start;
    let aside = vec2i(spot * SUBPIXELS) - start;
    let estimate = f32(along.x) * f32(aside.y) - f32(along.y) * f32(aside.x);
    if abs(estimate) > 1073741824.0 {
        return estimate > 0.0;
    }
    let side = along.x * aside.y - along.y * aside.x;
    let top_or_left = along.y < 0 || (along.y == 0 && along.x > 0);
    return side > 0 || (side == 0 && top_or_left);
}

fn inside(shape: Varying, spot: vec2f) -> bool {
    let low = shape.box.xy;
    let high = shape.box.zw;
    let width = vec2f(shape.params.z);
    switch shape.kind & 0xffu {
        case SHAPE_FRAME: {
            return within(spot, low, high) && !within(spot, low + width, high - width);
        }
        case SHAPE_LINE: {
            // The four corners are in the box and then the params.
            return edge_keeps(shape.box.xy, shape.box.zw, spot)
                && edge_keeps(shape.box.zw, shape.params.xy, spot)
                && edge_keeps(shape.params.xy, shape.params.zw, spot)
                && edge_keeps(shape.params.zw, shape.box.xy, spot);
        }
        default: {
            return within(spot, low, high);
        }
    }
}

// box_coverage is how much of the pixel centred at spot a box with rounded
// corners covers: all of it half a pixel or more inside the outline, none half
// a pixel or more outside. The distance is taken from the nearer edges, not
// from the middle, so that it stays exact beside the edge of a large box.
fn box_coverage(spot: vec2f, low: vec2f, high: vec2f, radius: f32) -> f32 {
    let q = max(low - spot, spot - high) + radius;
    let distance = length(max(q, vec2f(0.0))) + min(max(q.x, q.y), 0.0) - radius;
    return clamp(0.5 - distance, 0.0, 1.0);
}

// radius_at is the radius of the corner of the quarter of the box spot is in,
// zero when that corner is square.
fn radius_at(shape: Varying, spot: vec2f) -> f32 {
    let first = spot < (shape.box.xy + shape.box.zw) * 0.5;
    var corner = CORNER_BOTTOM_RIGHT;
    if all(first) {
        corner = CORNER_TOP_LEFT;
    } else if first.y {
        corner = CORNER_TOP_RIGHT;
    } else if first.x {
        corner = CORNER_BOTTOM_LEFT;
    }
    return select(0.0, shape.params.x, (((shape.kind >> 16u) & 0xffu) & corner) != 0u);
}

// round_coverage is that of a rounded fill, or of a ring: its outer box less
// the box inside it, when one is left. The two coverages are subtracted, so
// that a ring thinner than a pixel covers its width and not more.
fn round_coverage(shape: Varying, spot: vec2f) -> f32 {
    let low = shape.box.xy;
    let high = shape.box.zw;
    let radius = radius_at(shape, spot);
    var covered = box_coverage(spot, low, high, radius);
    let width = shape.params.z;
    if (shape.kind & 0xffu) == SHAPE_RING && all(high - low > vec2f(2.0 * width)) {
        covered -= box_coverage(spot, low + width, high - width, max(radius - width, 0.0));
    }
    return covered;
}

// eighth_bits is a value as an 8-bit channel keeps it.
fn eighth_bits(value: vec4f) -> vec4f {
    return floor(value * 255.0 + 0.5) / 255.0;
}

@fragment
fn fragment_main(shape: Varying) -> @location(0) vec4f {
    // The centre of the pixel, in pixels from the top left of the target.
    let centre = shape.position.xy;
    switch (shape.kind >> 8u) & 0xffu {
        case AA_VECTOR_8: {
            // The sample points of D3D11's standard eight, in 16ths. The
            // reference moves the geometry by an offset, so the sample is the
            // centre less it.
            var offsets = array<vec2f, 8>(
                vec2f(1.0, -3.0), vec2f(-1.0, 3.0), vec2f(5.0, 1.0), vec2f(-3.0, -5.0),
                vec2f(-5.0, 5.0), vec2f(-7.0, -1.0), vec2f(3.0, 7.0), vec2f(7.0, -7.0));
            var covered = 0.0;
            for (var i = 0; i < 8; i++) {
                if inside(shape, centre - offsets[i] / 16.0) {
                    covered += 1.0;
                }
            }
            return color_at(shape, centre.y) * (covered / 8.0);
        }
        case AA_TRIANGLES_4: {
            // Four samples, each with the color of its own height, stored in 8
            // bits before they are averaged.
            var sum = vec4f(0.0);
            for (var i = 0u; i < 4u; i++) {
                let offset = vec2f(f32(i & 1u), f32(i >> 1u)) * 0.5 - 0.25;
                let spot = centre + offset;
                if inside(shape, spot) {
                    sum += eighth_bits(color_at(shape, spot.y));
                }
            }
            return sum / 4.0;
        }
        case AA_SDF: {
            return color_at(shape, centre.y) * round_coverage(shape, centre);
        }
        default: {
            if inside(shape, centre) {
                return color_at(shape, centre.y);
            }
            return vec4f(0.0);
        }
    }
}
