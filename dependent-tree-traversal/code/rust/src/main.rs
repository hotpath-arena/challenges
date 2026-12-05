use std::io::{self, Read, Write};

#[derive(Clone, Copy, Default)]
struct Node {
    key: u32,
    child: [u32; 2],
}

fn next(input: &mut &[u8]) -> u32 {
    while input.first().is_some_and(|&byte| byte <= b' ') {
        *input = &input[1..];
    }
    let mut value = 0;
    while let Some(&byte @ b'0'..=b'9') = input.first() {
        value = value * 10 + u32::from(byte - b'0');
        *input = &input[1..];
    }
    value
}

fn main() -> io::Result<()> {
    let mut bytes = Vec::new();
    io::stdin().read_to_end(&mut bytes)?;
    let mut input = bytes.as_slice();
    let n = next(&mut input) as usize;
    let q = next(&mut input);
    let mut tree = vec![Node::default(); n + 1];
    for node in &mut tree[1..] {
        node.key = next(&mut input);
        node.child = [next(&mut input), next(&mut input)];
    }

    let mut output = io::BufWriter::new(io::stdout().lock());
    for _ in 0..q {
        let mut state = next(&mut input);
        let mut id = 1;
        loop {
            let node = tree[id];
            if node.child[0] == 0 {
                break;
            }
            let mixed = state.wrapping_mul(33).wrapping_add(node.key);
            state = mixed ^ (mixed >> 16);
            id = node.child[(state & 1) as usize] as usize;
        }
        writeln!(output, "{id}")?;
    }
    output.flush()
}
