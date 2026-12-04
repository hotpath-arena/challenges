use std::io::{self, Read, Write};

fn main() -> io::Result<()> {
    let mut input = String::new();
    io::stdin().read_to_string(&mut input)?;
    let mut tokens = input.split_whitespace();
    let size: usize = tokens.next().unwrap().parse().unwrap();
    let k: usize = tokens.next().unwrap().parse().unwrap();
    let mut values: Vec<i64> = tokens.take(size).map(|token| token.parse().unwrap()).collect();
    values.sort_unstable_by(|left, right| right.cmp(left));

    let mut output = io::BufWriter::new(io::stdout().lock());
    for (index, value) in values[..k].iter().enumerate() {
        if index > 0 {
            write!(output, " ")?;
        }
        write!(output, "{value}")?;
    }
    writeln!(output)?;
    output.flush()
}
