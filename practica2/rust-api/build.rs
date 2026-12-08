use std::env;
use std::path::PathBuf;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let manifest_dir = PathBuf::from(env::var("CARGO_MANIFEST_DIR").unwrap());
    println!("cargo:rerun-if-changed={}", manifest_dir.display());
    let proto_dir = manifest_dir.parent().unwrap().join("proto");
    let proto_path = proto_dir.join("evento.proto");

    tonic_prost_build::configure()
        .compile_protos(&[proto_path], &[proto_dir])?;
    Ok(())
}