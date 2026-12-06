use std::cmp::Reverse;
use std::collections::{BinaryHeap, HashMap};
use std::io::{self, Read, Write};

fn side(side: &str) -> usize {
    if side == "B" {
        0
    } else {
        1
    }
}

fn main() -> io::Result<()> {
    let mut input = String::new();
    io::stdin().read_to_string(&mut input)?;
    let mut tokens = input.split_ascii_whitespace();
    let count: usize = tokens.next().unwrap().parse().unwrap();
    let mut queues = [BinaryHeap::new(), BinaryHeap::new()];
    let mut remaining = HashMap::<u64, u64>::new();
    let mut fills = Vec::new();
    let mut out = io::BufWriter::new(io::stdout().lock());
    for sequence in 0..count {
        match tokens.next().unwrap() {
            "ADD" => {
                let id = tokens.next().unwrap().parse::<u64>().unwrap();
                let index = side(tokens.next().unwrap());
                let price = tokens.next().unwrap().parse::<i64>().unwrap();
                let qty = tokens.next().unwrap().parse().unwrap();
                let priority = if index == 0 { price } else { -price };
                queues[index].push((priority, Reverse(sequence), id));
                remaining.insert(id, qty);
            }
            "CANCEL" => {
                let id: u64 = tokens.next().unwrap().parse().unwrap();
                let qty: u64 = tokens.next().unwrap().parse().unwrap();
                *remaining.get_mut(&id).unwrap() -= qty;
            }
            "EXEC" => {
                let index = side(tokens.next().unwrap());
                let mut qty: u64 = tokens.next().unwrap().parse().unwrap();
                let queue = &mut queues[index];
                fills.clear();
                while qty > 0 {
                    let &(_, _, id) = queue.peek().unwrap();
                    let left = remaining.get_mut(&id).unwrap();
                    if *left == 0 {
                        queue.pop();
                    } else {
                        let take = qty.min(*left);
                        *left -= take;
                        qty -= take;
                        fills.push((id, take));
                    }
                }
                write!(out, "{}", fills.len())?;
                for &(id, take) in &fills {
                    write!(out, " {id} {take}")?;
                }
                writeln!(out)?;
            }
            _ => unreachable!(),
        }
    }
    out.flush()
}
