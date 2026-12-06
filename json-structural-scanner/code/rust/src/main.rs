use std::io::{self, BufWriter, Read, Write};

fn main() -> io::Result<()> {
    let mut data = Vec::new();
    io::stdin().read_to_end(&mut data)?;
    let mut out = BufWriter::with_capacity(64 * 1024, io::stdout().lock());
    let (mut in_string, mut escaped, mut first) = (false, false, true);
    for (offset, byte) in data.into_iter().enumerate() {
        if in_string {
            if escaped {
                escaped = false;
            } else if byte == b'\\' {
                escaped = true;
            } else if byte == b'"' {
                in_string = false;
            }
        } else if byte == b'"' {
            in_string = true;
        } else if matches!(byte, b'{' | b'}' | b'[' | b']' | b':' | b',') {
            if !first {
                write!(out, " ")?;
            }
            first = false;
            write!(out, "{offset}")?;
        }
    }
    writeln!(out)?;
    out.flush()
}
