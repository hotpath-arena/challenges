use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut data = Vec::new();
    io::stdin().read_to_end(&mut data)?;
    let dim = |i| u32::from_le_bytes(data[i..i + 4].try_into().unwrap()) as usize;
    let (g, t, d) = (dim(0), dim(4), dim(8));
    let values: Vec<f64> = data[12..]
        .chunks_exact(4)
        .map(|w| f32::from_le_bytes(w.try_into().unwrap()) as f64)
        .collect();
    let (q, cache) = values.split_at(4 * g * d);
    let (k, v) = cache.split_at(g * t * d);
    let mut scores = vec![0.0; t];
    let mut row = vec![0.0; d];
    let mut out = io::BufWriter::new(io::stdout().lock());
    for (h, query) in q.chunks_exact(d).enumerate() {
        let start = h / 4 * t * d;
        let mut maximum = f64::NEG_INFINITY;
        for (i, key) in k[start..start + t * d].chunks_exact(d).enumerate() {
            scores[i] = query.iter().zip(key).map(|(x, y)| x * y).sum::<f64>() / (d as f64).sqrt();
            maximum = maximum.max(scores[i]);
        }
        row.fill(0.0);
        let mut total = 0.0;
        for (&score, value) in scores.iter().zip(v[start..start + t * d].chunks_exact(d)) {
            let weight = (score - maximum).exp();
            total += weight;
            for (y, x) in row.iter_mut().zip(value) {
                *y += weight * x;
            }
        }
        for (i, value) in row.iter().enumerate() {
            if i != 0 {
                write!(out, " ")?;
            }
            write!(out, "{:.9}", value / total)?;
        }
        writeln!(out)?;
    }
    out.flush()
}
