use std::error::Error;
use std::fs::{File, OpenOptions};
use std::io::{Read, Write, stdin};
use std::os::unix::fs::OpenOptionsExt;

use blind_rsa_signatures::{
    BlindMessage, BlindSignature, BlindingResult, DefaultRng, MessageRandomizer,
    PublicKeySha384PSSRandomized, Secret,
};

fn hexadecimal(input: &str) -> Result<Vec<u8>, Box<dyn Error>> {
    if !input.is_ascii() || input.len() % 2 != 0 {
        return Err("invalid hex field".into());
    }
    (0..input.len())
        .step_by(2)
        .map(|index| Ok(u8::from_str_radix(&input[index..index + 2], 16)?))
        .collect()
}

fn emit(label: &str, bytes: &[u8]) {
    print!("{label} ");
    for byte in bytes {
        print!("{byte:02x}");
    }
    println!();
}

fn main() -> Result<(), Box<dyn Error>> {
    let mode = std::env::args().nth(1).ok_or("missing operation")?;
    let path = std::env::args().nth(2).ok_or("missing fixture path")?;
    let mut input = String::new();
    stdin().read_to_string(&mut input)?;
    let mut fields = input.lines();
    let key = PublicKeySha384PSSRandomized::from_der(&hexadecimal(fields.next().ok_or("key")?)?)?;
    let message = hexadecimal(fields.next().ok_or("message")?)?;
    if mode == "blind" {
        let result = key.blind(&mut DefaultRng, &message)?;
        let prefix = result.msg_randomizer.ok_or("empty message randomizer")?;
        let mut fixture = OpenOptions::new().create_new(true).write(true).mode(0o600).open(path)?;
        fixture.write_all(&prefix.0)?;
        fixture.write_all(&result.secret.0)?;
        fixture.write_all(&result.blind_message.0)?;
        fixture.sync_all()?;
        emit("blinded", &result.blind_message.0);
        return Ok(());
    }
    if mode == "request" || mode == "finalize" {
        let mut saved = Vec::new();
        let mut fixture = File::open(path)?;
        fixture.read_to_end(&mut saved)?;
        if saved.len() != 32 + 2 * 384 {
            return Err("invalid RSA-3072 fixture length".into());
        }
        let (prefix, rest) = saved.split_at(32);
        let (secret, blinded) = rest.split_at(384);
        if mode == "request" {
            emit("blinded", blinded);
            return Ok(());
        }
        let signature = BlindSignature(hexadecimal(fields.next().ok_or("signature")?)?);
        let result = BlindingResult {
            blind_message: BlindMessage(blinded.to_vec()),
            secret: Secret(secret.to_vec()),
            msg_randomizer: Some(MessageRandomizer(prefix.try_into()?)),
        };
        let unblinded = key.finalize(&signature, &result, message)?;
        emit("signature", &unblinded.0);
        emit("prefix", prefix);
        return Ok(());
    }
    Err("unknown operation".into())
}
