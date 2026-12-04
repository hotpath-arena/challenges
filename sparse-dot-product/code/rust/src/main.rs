use std::io::{self, Read};

struct Pair {
    index: i32,
    value: i32,
}

fn next_int(input: &[u8], pos: &mut usize) -> i32 {
    while input[*pos].is_ascii_whitespace() {
        *pos += 1;
    }
    let sign = match input[*pos] {
        b'-' => {
            *pos += 1;
            -1
        }
        b'+' => {
            *pos += 1;
            1
        }
        _ => 1,
    };
    let mut value = 0;
    while let Some(&digit) = input.get(*pos).filter(|digit| digit.is_ascii_digit()) {
        value = 10 * value + i32::from(digit - b'0');
        *pos += 1;
    }
    sign * value
}

fn read_vector(input: &[u8], pos: &mut usize, count: i32) -> Vec<Pair> {
    (0..count)
        .map(|_| Pair {
            index: next_int(input, pos),
            value: next_int(input, pos),
        })
        .collect()
}

fn dot(a: &[Pair], b: &[Pair]) -> i64 {
    let (mut i, mut j) = (0, 0);
    let mut sum = 0;
    while i < a.len() && j < b.len() {
        // The smaller index cannot match: the other vector only increases.
        match a[i].index.cmp(&b[j].index) {
            std::cmp::Ordering::Less => i += 1,
            std::cmp::Ordering::Greater => j += 1,
            std::cmp::Ordering::Equal => {
                sum += i64::from(a[i].value) * i64::from(b[j].value);
                i += 1;
                j += 1;
            }
        }
    }
    sum
}

fn main() -> io::Result<()> {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input)?;
    let mut pos = 0;
    let n = next_int(&input, &mut pos);
    let m = next_int(&input, &mut pos);
    let a = read_vector(&input, &mut pos, n);
    let b = read_vector(&input, &mut pos, m);
    println!("{}", dot(&a, &b));
    Ok(())
}
