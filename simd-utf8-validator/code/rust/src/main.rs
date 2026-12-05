use std::io::{self, Read};

fn count_utf8(data: &[u8]) -> Option<usize> {
    let mut i = 0;
    let mut count = 0;
    while i < data.len() {
        let (width, low, high) = match data[i] {
            0x00..=0x7f => (1, 0, 0),
            0xc2..=0xdf => (2, 0x80, 0xbf),
            0xe0 => (3, 0xa0, 0xbf),
            0xed => (3, 0x80, 0x9f),
            0xe1..=0xec | 0xee..=0xef => (3, 0x80, 0xbf),
            0xf0 => (4, 0x90, 0xbf),
            0xf4 => (4, 0x80, 0x8f),
            0xf1..=0xf3 => (4, 0x80, 0xbf),
            _ => return None,
        };
        if width > 1 {
            let seq = data.get(i..i + width)?;
            if !(low..=high).contains(&seq[1])
                || !seq[2..].iter().all(|b| (0x80..=0xbf).contains(b))
            {
                return None;
            }
        }
        count += 1;
        i += width;
    }
    Some(count)
}

fn main() -> io::Result<()> {
    let mut data = Vec::new();
    io::stdin().read_to_end(&mut data)?;
    match count_utf8(&data) {
        Some(count) => println!("{count}"),
        None => println!("INVALID"),
    }
    Ok(())
}
