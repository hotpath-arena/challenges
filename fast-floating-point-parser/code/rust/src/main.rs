use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut input = String::new();
    io::stdin().read_to_string(&mut input)?;
    let mut out = io::BufWriter::new(io::stdout().lock());
    for token in input.split(|c| matches!(c, ' ' | '\t' | '\n' | '\r' | '\x0b' | '\x0c'))
        .filter(|token| !token.is_empty()).skip(1)
    {
        let value: f32 = token.parse().unwrap();
        writeln!(out, "{:08x}", value.to_bits())?;
    }
    out.flush()
}
