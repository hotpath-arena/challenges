use std::io::{self, Read, Write};

fn half(data: &[u8]) -> f64 {
    let bits = u16::from_le_bytes(data[..2].try_into().unwrap());
    let exponent = i32::from((bits >> 10) & 31);
    let fraction = bits & 1023;
    let value = if exponent == 0 {
        f64::from(fraction) * 2f64.powi(-24)
    } else {
        f64::from(1024 + fraction) * 2f64.powi(exponent - 25)
    };
    if bits >> 15 != 0 {
        -value
    } else {
        value
    }
}

fn scale_minimum(s: &[u8], g: usize) -> (u8, u8) {
    if g < 4 {
        (s[g] & 63, s[g + 4] & 63)
    } else {
        (
            (s[g + 4] & 15) | ((s[g - 4] >> 6) << 4),
            (s[g + 4] >> 4) | ((s[g] >> 6) << 4),
        )
    }
}

fn dot(q: &[u8], a: &[u8]) -> f64 {
    let (d, dmin) = (half(q), half(&q[2..]));
    let delta = f32::from_le_bytes(a[..4].try_into().unwrap()) as f64;
    let mut sum = 0.0;
    for g in 0..8 {
        let (scale, minimum) = scale_minimum(&q[4..16], g);
        for i in 0..32 {
            let quant = (q[16 + g / 2 * 32 + i] >> (4 * (g % 2))) & 15;
            let weight = d * f64::from(scale) * f64::from(quant) - dmin * f64::from(minimum);
            let activation = delta * f64::from(a[4 + g * 32 + i] as i8);
            sum += weight * activation;
        }
    }
    sum
}

fn main() -> io::Result<()> {
    let mut data = Vec::new();
    io::stdin().read_to_end(&mut data)?;
    let dim = |i| u32::from_le_bytes(data[i..i + 4].try_into().unwrap()) as usize;
    let (rows, blocks) = (dim(0), dim(4));
    let (activations, weights) = data[8..].split_at(blocks * 292);
    let mut out = io::BufWriter::new(io::stdout().lock());
    for row in weights.chunks_exact(blocks * 144).take(rows) {
        let sum: f64 = row
            .chunks_exact(144)
            .zip(activations.chunks_exact(292))
            .map(|(q, a)| dot(q, a))
            .sum();
        writeln!(out, "{sum:.9}")?;
    }
    out.flush()
}
