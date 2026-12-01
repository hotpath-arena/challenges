use std::io::{self, Read};

fn main() -> io::Result<()> {
    let mut input = String::new();
    io::stdin().read_to_string(&mut input)?;

    let mut sum = 0i64;
    for token in input.split_ascii_whitespace() {
        // The final exact sum fits in i64 even if a partial sum does not.
        sum = sum.wrapping_add(token.parse::<i64>().expect("valid integer"));
    }
    println!("{sum}");
    Ok(())
}
