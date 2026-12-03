use std::io::{self, Read};

fn main() -> io::Result<()> {
    let mut input = io::stdin().lock();
    let mut counts = [0_u64; 256];
    let mut buffer = [0_u8; 32 * 1024];
    loop {
        let size = input.read(&mut buffer)?;
        if size == 0 {
            break;
        }
        for &value in &buffer[..size] {
            counts[usize::from(value)] += 1;
        }
    }

    for (value, count) in counts.iter().enumerate() {
        if value > 0 {
            print!(" ");
        }
        print!("{count}");
    }
    println!();
    Ok(())
}
