use std::io::{self, BufWriter, Read, Write};

fn main() -> io::Result<()> {
    let mut input = io::stdin().lock();
    let mut out = BufWriter::with_capacity(64 * 1024, io::stdout().lock());
    let mut buffer = [0; 64 * 1024];
    let (mut value, mut total, mut shift) = (0u64, 0u64, 0);
    loop {
        let n = input.read(&mut buffer)?;
        if n == 0 {
            break;
        }
        for &byte in &buffer[..n] {
            value |= u64::from(byte & 0x7f) << shift;
            if byte & 0x80 != 0 {
                shift += 7;
            } else {
                total += value;
                writeln!(out, "{total}")?;
                value = 0;
                shift = 0;
            }
        }
    }
    out.flush()
}
