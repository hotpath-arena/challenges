use std::io::{self, Read};

struct Container<'a> {
    key: u16,
    count: usize,
    data: &'a [u8],
}

fn half(data: &[u8], at: usize) -> u16 {
    u16::from_le_bytes(data[at..at + 2].try_into().unwrap())
}

fn word(data: &[u8], at: usize) -> usize {
    u32::from_le_bytes(data[at..at + 4].try_into().unwrap()) as usize
}

fn containers(data: &[u8]) -> Vec<Container<'_>> {
    let n = word(data, 4);
    (0..n)
        .map(|i| {
            let key = half(data, 8 + 4 * i);
            let count = half(data, 10 + 4 * i) as usize + 1;
            let offset = word(data, 8 + 4 * (n + i));
            let size = if count <= 4096 { 2 * count } else { 8192 };
            Container {
                key,
                count,
                data: &data[offset..offset + size],
            }
        })
        .collect()
}

fn overlap(a: &Container<'_>, b: &Container<'_>) -> u64 {
    match (a.count <= 4096, b.count <= 4096) {
        (false, false) => a
            .data
            .iter()
            .zip(b.data)
            .map(|(&x, &y)| (x & y).count_ones() as u64)
            .sum(),
        (true, true) => {
            let (mut i, mut j, mut count) = (0, 0, 0);
            while i < a.count && j < b.count {
                let (x, y) = (half(a.data, 2 * i), half(b.data, 2 * j));
                if x == y {
                    count += 1;
                }
                if x <= y {
                    i += 1;
                }
                if y <= x {
                    j += 1;
                }
            }
            count
        }
        (true, false) => (0..a.count)
            .filter(|&i| {
                let x = half(a.data, 2 * i) as usize;
                b.data[x / 8] & (1 << (x % 8)) != 0
            })
            .count() as u64,
        (false, true) => overlap(b, a),
    }
}

fn main() -> io::Result<()> {
    let mut data = Vec::new();
    io::stdin().read_to_end(&mut data)?;
    let cut = 8 + word(&data, 0);
    let a = containers(&data[8..cut]);
    let b = containers(&data[cut..]);
    let (mut i, mut j, mut count) = (0, 0, 0u64);
    while i < a.len() && j < b.len() {
        let (x, y) = (&a[i], &b[j]);
        if x.key == y.key {
            count += overlap(x, y);
        }
        if x.key <= y.key {
            i += 1;
        }
        if y.key <= x.key {
            j += 1;
        }
    }
    println!("{count}");
    Ok(())
}
