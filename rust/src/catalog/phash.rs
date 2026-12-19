//! goimagehash v1.1.0 PerceptionHash with nfnt/resize Bilinear, ported bit for bit for
//! 8-bit RGBA/NRGBA images, plus the ±3° rotation of image_processor.go.
//!
//! Go decodes JPEG and lossy WebP to *image.YCbCr and resizes in YCbCr space; the image
//! crate yields RGB, which takes the RGBA path here. PNG hashes match Go exactly; JPEG and
//! WebP hashes can differ by a few bits (decoder IDCT and colour conversion differ).

/// The pixel layouts Go's resize distinguishes (Bounds().Min is always (0,0) here).
#[derive(Clone)]
pub enum Img {
    /// *image.RGBA: premultiplied alpha.
    Rgba { w: usize, h: usize, pix: Vec<u8> },
    /// *image.NRGBA: straight alpha.
    Nrgba { w: usize, h: usize, pix: Vec<u8> },
}

impl Img {
    pub fn dims(&self) -> (usize, usize) {
        match self {
            Img::Rgba { w, h, .. } | Img::Nrgba { w, h, .. } => (*w, *h),
        }
    }
    fn pix(&self) -> &[u8] {
        match self {
            Img::Rgba { pix, .. } | Img::Nrgba { pix, .. } => pix,
        }
    }

    /// Maps a decoded image to the Go type its decoder would produce: opaque RGB to
    /// *image.RGBA, RGBA to *image.NRGBA; other layouts are converted to NRGBA.
    pub fn from_dynamic(img: &image::DynamicImage) -> Img {
        let (w, h) = (img.width() as usize, img.height() as usize);
        match img {
            image::DynamicImage::ImageRgb8(rgb) => {
                let mut pix = Vec::with_capacity(w * h * 4);
                for p in rgb.pixels() {
                    pix.extend_from_slice(&[p[0], p[1], p[2], 255]);
                }
                Img::Rgba { w, h, pix }
            }
            other => Img::Nrgba { w, h, pix: other.to_rgba8().into_raw() },
        }
    }
}

const DCT64: [u64; 32] = [0x3ffffd886084cd0c, 0x3fffe9cdad01883a, 0x3fffc26470e19fd4, 0x3fff8764fa714ba9, 0x3fff38f3ac64e589, 0x3ffed740e7684963, 0x3ffe6288ec48e112, 0x3ffddb13b6ccc23c, 0x3ffd4134d14dc93a, 0x3ffc954b213411f5, 0x3ffbd7c0ac6f9529, 0x3ffb090a58150200, 0x3ffa29a7a0462782, 0x3ff93a22499263fc, 0x3ff83b0e0bff976e, 0x3ff72d0837efff97, 0x3ff610b7551d2cdf, 0x3ff4e6cabbe3e5ea, 0x3ff3affa292050ba, 0x3ff26d054cdd12e0, 0x3ff11eb3541b4b24, 0x3fef8ba4dbf89abc, 0x3fecc66e9931c45e, 0x3fe9ef7943a8ed89, 0x3fe7088530fa45a1, 0x3fe4135c94176602, 0x3fe111d262b1f678, 0x3fdc0b826a7e4f62, 0x3fd5e214448b3fcb, 0x3fcf564e56a97314, 0x3fc2d52092ce19f8, 0x3fa92155f7a36678];
const DCT32: [u64; 16] = [0x3ffff621e3796d7e, 0x3fffa7557f08a517, 0x3fff0a7efb9230d8, 0x3ffe212104f686e5, 0x3ffced7af43cc773, 0x3ffb728345196e3e, 0x3ff9b3e047f38741, 0x3ff7b5df226aafaf, 0x3ff57d69348ceca0, 0x3ff30ff7fce17036, 0x3ff073879922ffee, 0x3feb5d1009e15cc2, 0x3fe58f9a75ab1fdd, 0x3fdf19f97b215f1e, 0x3fd2c8106e8e613a, 0x3fb91f65f10dd825];
const DCT16: [u64; 8] = [0x3fffd88da3d12525, 0x3ffe9f4156c62dda, 0x3ffc38b2f180bdb1, 0x3ff8bc806b151741, 0x3ff44cf325091dd7, 0x3fee2b5d3806f63e, 0x3fe294062ed59f04, 0x3fc917a6bc29b438];
const DCT8: [u64; 4] = [0x3fff6297cff75cb0, 0x3ffa9b66290ea1a4, 0x3ff1c73b39ae68c9, 0x3fd8f8b83c69a60c];
const DCT4: [u64; 2] = [0x3ffd906bcf328d46, 0x3fe87de2a6aea964];
const DCT2: u64 = 0x3ff6a09e667f3bcd;
// Go's math.Sincos(±3·π/180), so rotation sampling cannot differ in the last bit.
const SIN3: u64 = 0x3faacbc748efc90d;
const COS3: u64 = 0x3feff4c5ed12e61d;

fn f(bits: u64) -> f64 {
    f64::from_bits(bits)
}

/// Go: PerceptualImageHasher.CalculateHash.
pub fn perception_hash(img: &Img) -> i64 {
    let resized = resize64(img);
    let mut pixels = gray(&resized);
    dct2d_fast64(&mut pixels);
    let mut flat = [0f64; 64];
    for i in 0..8 {
        for j in 0..8 {
            flat[8 * i + j] = pixels[i * 64 + j];
        }
    }
    let median = median_fast64(&flat);
    let mut hash: u64 = 0;
    for (idx, p) in flat.iter().enumerate() {
        if *p > median {
            hash |= 1 << (64 - idx - 1);
        }
    }
    hash as i64
}

/// resize.Resize(64, 64, img, resize.Bilinear) for RGBA/NRGBA input.
fn resize64(img: &Img) -> Img {
    let (w, h) = img.dims();
    if w == 64 && h == 64 || w == 0 || h == 0 {
        return img.clone();
    }
    let scale_x = w as f64 / 64.0;
    let scale_y = h as f64 / 64.0;
    // horizontal pass into a transposed temporary image (width h, height 64)
    let (coeffs, offset, len) = weights8(64, 2, 1.0, scale_x);
    let mut temp = vec![0u8; h * 64 * 4];
    resize_pass(img.pix(), w * 4, w, h, matches!(img, Img::Nrgba { .. }), &mut temp, h, 64, &coeffs, &offset, len);
    let (coeffs, offset, len) = weights8(64, 2, 1.0, scale_y);
    let mut result = vec![0u8; 64 * 64 * 4];
    resize_pass(&temp, h * 4, h, 64, false, &mut result, 64, 64, &coeffs, &offset, len);
    Img::Rgba { w: 64, h: 64, pix: result }
}

fn linear(x: f64) -> f64 {
    let x = x.abs();
    if x <= 1.0 { 1.0 - x } else { 0.0 }
}

/// nfnt createWeights8
fn weights8(dy: usize, taps: usize, blur: f64, scale: f64) -> (Vec<i16>, Vec<i64>, usize) {
    let filter_length = taps * ((blur * scale).ceil().max(1.0) as usize);
    let filter_factor = (1.0 / (blur * scale)).min(1.0);
    let mut coeffs = vec![0i16; dy * filter_length];
    let mut start = vec![0i64; dy];
    for y in 0..dy {
        let mut interp_x = scale * (y as f64 + 0.5) - 0.5;
        start[y] = interp_x as i64 - (filter_length / 2) as i64 + 1;
        interp_x -= start[y] as f64;
        for i in 0..filter_length {
            let v = (interp_x - i as f64) * filter_factor;
            coeffs[y * filter_length + i] = (linear(v) * 256.0) as i16;
        }
    }
    (coeffs, start, filter_length)
}

fn clamp_u8(v: i32) -> u8 {
    v.clamp(0, 255) as u8
}

/// nfnt resizeRGBA / resizeNRGBA: `out` is (out_w x out_h), out x indexes input rows.
#[allow(clippy::too_many_arguments)]
fn resize_pass(input: &[u8], in_stride: usize, in_w: usize, _in_h: usize, nrgba: bool, out: &mut [u8], out_w: usize, out_h: usize, coeffs: &[i16], offset: &[i64], filter_length: usize) {
    let max_x = in_w as i64 - 1;
    for x in 0..out_w {
        let row = &input[x * in_stride..];
        for y in 0..out_h {
            let mut rgba = [0i32; 4];
            let mut sum: i32 = 0;
            let start = offset[y];
            let ci = y * filter_length;
            for i in 0..filter_length {
                let coeff = coeffs[ci + i] as i32;
                if coeff == 0 {
                    continue;
                }
                let xi = start + i as i64;
                let xi = if xi >= 0 && xi < max_x {
                    xi as usize * 4
                } else if xi >= max_x {
                    4 * max_x as usize
                } else {
                    0
                };
                if nrgba {
                    let a = row[xi + 3] as i32;
                    rgba[0] += coeff * (row[xi] as i32 * a / 0xff);
                    rgba[1] += coeff * (row[xi + 1] as i32 * a / 0xff);
                    rgba[2] += coeff * (row[xi + 2] as i32 * a / 0xff);
                    rgba[3] += coeff * a;
                } else {
                    for c in 0..4 {
                        rgba[c] += coeff * row[xi + c] as i32;
                    }
                }
                sum += coeff;
            }
            let xo = y * out_w * 4 + x * 4;
            for c in 0..4 {
                // Go's int32 division truncates toward zero, like Rust's.
                out[xo + c] = clamp_u8(rgba[c] / sum);
            }
        }
    }
}

/// transforms.Rgb2GrayFast on a 64x64 image.
fn gray(img: &Img) -> Vec<f64> {
    let (w, h) = img.dims();
    let mut pixels = vec![0f64; 4096];
    if w != h || w != 64 {
        return pixels;
    }
    let pix = img.pix();
    for i in 0..64 {
        for j in 0..64 {
            let o = (i * 64 + j) * 4;
            let (r, g, b) = match img {
                // RGBA: color.RGBA.RGBA() then /257 and /256 give the 8-bit values back.
                Img::Rgba { .. } => (pix[o] as u32, pix[o + 1] as u32, pix[o + 2] as u32),
                Img::Nrgba { .. } => {
                    let a = pix[o + 3] as u32;
                    let a16 = a | a << 8;
                    let ch = |c: u8| {
                        let c = c as u32;
                        (c | c << 8) * a16 / 0xffff
                    };
                    (ch(pix[o]) / 257, ch(pix[o + 1]) / 257, ch(pix[o + 2]) / 256)
                }
            };
            let (r, g, b) = match img {
                Img::Rgba { .. } => (r, g, (b * 257) / 256),
                Img::Nrgba { .. } => (r, g, b),
            };
            pixels[j + i * 64] = 0.299 * r as f64 + 0.587 * g as f64 + 0.114 * b as f64;
        }
    }
    pixels
}

fn dct2d_fast64(input: &mut [f64]) {
    for i in 0..64 {
        dct1d_fast64(&mut input[i * 64..i * 64 + 64]);
    }
    for i in 0..64 {
        let mut row = [0f64; 64];
        for j in 0..64 {
            row[j] = input[i + j * 64];
        }
        dct1d_fast64(&mut row);
        for j in 0..64 {
            input[i + j * 64] = row[j];
        }
    }
}

fn dct1d_fast64(input: &mut [f64]) {
    let mut temp = [0f64; 64];
    for i in 0..32 {
        let (x, y) = (input[i], input[63 - i]);
        temp[i] = x + y;
        temp[i + 32] = (x - y) / f(DCT64[i]);
    }
    let (a, b) = temp.split_at_mut(32);
    fwd32(a);
    fwd32(b);
    for i in 0..31 {
        input[i * 2] = temp[i];
        input[i * 2 + 1] = temp[i + 32] + temp[i + 33];
    }
    input[62] = temp[31];
    input[63] = temp[63];
}

fn fwd32(input: &mut [f64]) {
    let mut temp = [0f64; 32];
    for i in 0..16 {
        let (x, y) = (input[i], input[31 - i]);
        temp[i] = x + y;
        temp[i + 16] = (x - y) / f(DCT32[i]);
    }
    let (a, b) = temp.split_at_mut(16);
    fwd16(a);
    fwd16(b);
    for i in 0..15 {
        input[i * 2] = temp[i];
        input[i * 2 + 1] = temp[i + 16] + temp[i + 17];
    }
    input[30] = temp[15];
    input[31] = temp[31];
}

fn fwd16(input: &mut [f64]) {
    let mut temp = [0f64; 16];
    for i in 0..8 {
        let (x, y) = (input[i], input[15 - i]);
        temp[i] = x + y;
        temp[i + 8] = (x - y) / f(DCT16[i]);
    }
    let (a, b) = temp.split_at_mut(8);
    fwd8(a);
    fwd8(b);
    for i in 0..7 {
        input[i * 2] = temp[i];
        input[i * 2 + 1] = temp[i + 8] + temp[i + 9];
    }
    input[14] = temp[7];
    input[15] = temp[15];
}

fn fwd8(input: &mut [f64]) {
    let mut temp = [0f64; 8];
    for i in 0..4 {
        temp[i] = input[i] + input[7 - i];
        temp[i + 4] = (input[i] - input[7 - i]) / f(DCT8[i]);
    }
    let (a, b) = temp.split_at_mut(4);
    fwd4(a);
    fwd4(b);
    input[0] = temp[0];
    input[1] = temp[4] + temp[5];
    input[2] = temp[1];
    input[3] = temp[5] + temp[6];
    input[4] = temp[2];
    input[5] = temp[6] + temp[7];
    input[6] = temp[3];
    input[7] = temp[7];
}

fn fwd4(input: &mut [f64]) {
    let (x0, y0, x1, y1) = (input[0], input[3], input[1], input[2]);
    let mut t0 = x0 + y0;
    let mut t1 = x1 + y1;
    let mut t2 = (x0 - y0) / f(DCT4[0]);
    let mut t3 = (x1 - y1) / f(DCT4[1]);
    let (x, y) = (t0, t1);
    t0 += t1;
    t1 = (x - y) / f(DCT2);
    let (x, y) = (t2, t3);
    t2 += t3;
    t3 = (x - y) / f(DCT2);
    input[0] = t0;
    input[1] = t2 + t3;
    input[2] = t1;
    input[3] = t3;
}

/// etcs.MedianOfPixelsFast64 (its quickselect, including the even-length average).
fn median_fast64(pixels: &[f64; 64]) -> f64 {
    let mut seq = *pixels;
    let k = 32;
    let (mut low, mut hi) = (0usize, 63usize);
    while low < hi {
        let pivot = low / 2 + hi / 2;
        let pivot_value = seq[pivot];
        let mut store = low;
        seq.swap(pivot, hi);
        for i in low..hi {
            if seq[i] < pivot_value {
                seq.swap(store, i);
                store += 1;
            }
        }
        seq.swap(hi, store);
        if k <= store {
            hi = store;
        } else {
            low = store + 1;
        }
    }
    seq[k - 1] / 2.0 + seq[k] / 2.0
}

/// Go: rotateImage (nearest neighbour, white background) for ±3 degrees.
pub fn rotate(img: &Img, degrees: i32) -> Img {
    let (w, h) = img.dims();
    let mut out = vec![255u8; w * h * 4];
    let sine = if degrees < 0 { -f(SIN3) } else { f(SIN3) };
    let cosine = f(COS3);
    let cx = (w as f64 - 1.0) / 2.0;
    let cy = (h as f64 - 1.0) / 2.0;
    let pix = img.pix();
    for y in 0..h {
        for x in 0..w {
            let dx = x as f64 - cx;
            let dy = y as f64 - cy;
            let sx = cosine * dx + sine * dy + cx;
            let sy = -sine * dx + cosine * dy + cy;
            let nx = sx.round() as i64;
            let ny = sy.round() as i64;
            if nx >= 0 && (nx as usize) < w && ny >= 0 && (ny as usize) < h {
                let s = (ny as usize * w + nx as usize) * 4;
                let d = (y * w + x) * 4;
                match img {
                    // NRGBA.Set(RGBA colour): un-premultiply (opaque pixels copy through).
                    Img::Rgba { .. } => {
                        let a = pix[s + 3] as u32;
                        for c in 0..3 {
                            let v = pix[s + c] as u32 * 0x101;
                            let a16 = a * 0x101;
                            out[d + c] = match a16 {
                                0xffff => (v >> 8) as u8,
                                0 => 0,
                                _ => ((v * 0xffff / a16) >> 8) as u8,
                            };
                        }
                        out[d + 3] = a as u8;
                    }
                    Img::Nrgba { .. } => out[d..d + 4].copy_from_slice(&pix[s..s + 4]),
                }
            }
        }
    }
    Img::Nrgba { w, h, pix: out }
}

#[cfg(test)]
mod tests {
    use super::*;

    /// Hashes computed by goimagehash in Go for PNGs written by Go (rust/testdata/catalog).
    #[test]
    fn png_hashes_match_go() {
        let dir = format!("{}/testdata/catalog", env!("CARGO_MANIFEST_DIR"));
        let want: serde_json::Value = serde_json::from_str(&std::fs::read_to_string(format!("{dir}/phash.json")).unwrap()).unwrap();
        for (name, hashes) in want.as_object().unwrap() {
            let decoded = image::load_from_memory(&std::fs::read(format!("{dir}/{name}.png")).unwrap()).unwrap();
            let img = Img::from_dynamic(&decoded);
            assert_eq!(matches!(img, Img::Rgba { .. }), hashes["decoded_type_rgba"] == 1, "{name}: decoded type");
            assert_eq!(perception_hash(&img), hashes["full"].as_i64().unwrap(), "{name} full");
            assert_eq!(perception_hash(&rotate(&img, -3)), hashes["rotate_-3"].as_i64().unwrap(), "{name} -3");
            assert_eq!(perception_hash(&rotate(&img, 3)), hashes["rotate_+3"].as_i64().unwrap(), "{name} +3");
        }
    }
}
