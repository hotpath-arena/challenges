use std::io::{self, Read, Write};

fn length(data: &[u8], at: &mut usize, nibble: usize) -> usize {
    let mut length = nibble;
    if nibble == 15 {
        loop {
            let b = data[*at] as usize;
            *at += 1;
            length += b;
            if b != 255 {
                break;
            }
        }
    }
    length
}

fn decode(data: &[u8], size: usize) -> Vec<u8> {
    let mut out = Vec::with_capacity(size);
    let mut at = 0;
    while at < data.len() {
        let token = data[at];
        at += 1;
        let literals = length(data, &mut at, (token >> 4) as usize);
        out.extend_from_slice(&data[at..at + literals]);
        at += literals;
        if at == data.len() {
            break;
        }
        let offset = u16::from_le_bytes(data[at..at + 2].try_into().unwrap()) as usize;
        at += 2;
        let count = length(data, &mut at, (token & 15) as usize) + 4;
        for _ in 0..count {
            out.push(out[out.len() - offset]);
        }
    }
    assert_eq!(out.len(), size);
    out
}

fn word(data: &[u8], at: usize) -> usize {
    u32::from_le_bytes(data[at..at + 4].try_into().unwrap()) as usize
}

fn main() -> io::Result<()> {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input)?;
    let mut out = io::BufWriter::new(io::stdout().lock());
    let mut at = 4;
    for _ in 0..word(&input, 0) {
        let compressed = word(&input, at);
        let size = word(&input, at + 4);
        at += 8;
        out.write_all(&decode(&input[at..at + compressed], size))?;
        at += compressed;
    }
    out.flush()
}
