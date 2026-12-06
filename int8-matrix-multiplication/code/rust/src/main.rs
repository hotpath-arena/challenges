use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input)?;
    let dimension = |offset| {
        u32::from_le_bytes(input[offset..offset + 4].try_into().unwrap()) as usize
    };
    let (m, n, k) = (dimension(0), dimension(4), dimension(8));
    let (a, b) = input[12..].split_at(m * k);
    let mut out = io::BufWriter::new(io::stdout().lock());
    for i in 0..m {
        for j in 0..n {
            let mut sum = 0i32;
            for p in 0..k {
                sum += i32::from(a[i * k + p] as i8) * i32::from(b[p * n + j] as i8);
            }
            if j > 0 {
                write!(out, " ")?;
            }
            write!(out, "{sum}")?;
        }
        writeln!(out)?;
    }
    out.flush()
}
