use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input)?;
    let rows = u32::from_le_bytes(input[..4].try_into().unwrap()) as usize;
    let width = u32::from_le_bytes(input[4..8].try_into().unwrap()) as usize;
    let values: Vec<f64> = input[8..]
        .chunks_exact(4)
        .map(|bytes| f64::from(f32::from_le_bytes(bytes.try_into().unwrap())))
        .collect();
    let (weights, inputs) = values.split_at(width);
    let mut out = io::BufWriter::new(io::stdout().lock());
    for row in inputs.chunks_exact(width).take(rows) {
        let sum: f64 = row.iter().map(|x| x * x).sum();
        let denominator = (sum / width as f64 + 1e-5).sqrt();
        for (i, (&x, &weight)) in row.iter().zip(weights).enumerate() {
            if i != 0 {
                write!(out, " ")?;
            }
            let y = x * weight / denominator;
            write!(out, "{y:.9}")?;
        }
        writeln!(out)?;
    }
    out.flush()
}
