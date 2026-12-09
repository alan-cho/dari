import argparse
import shutil
import subprocess
import sys
from pathlib import Path

import yaml

from dari_model.modelfile import derived_modelfile

QUANTIZATION = "q4_K_M"


def ollama_name(run: str) -> str:
    return f"dari-{run}"


def export(run_dir: Path) -> str:
    config = yaml.safe_load((run_dir / "config.yaml").read_text())
    fused = run_dir / "fused"
    subprocess.run(
        [
            sys.executable, "-m", "mlx_lm", "fuse",
            "--model", config["model"],
            "--adapter-path", str(run_dir / "adapters"),
            "--save-path", str(fused),
        ],
        check=True,
    )
    base = subprocess.run(
        ["ollama", "show", config["base_ollama"], "--modelfile"],
        check=True, capture_output=True, text=True,
    ).stdout
    modelfile = run_dir / "Modelfile"
    modelfile.write_text(derived_modelfile(base, str(fused.resolve())))
    name = ollama_name(run_dir.name)
    subprocess.run(["ollama", "create", name, "-q", QUANTIZATION, "-f", str(modelfile)], check=True)
    shutil.rmtree(fused)
    print(f"ollama model: {name}")
    return name


def main() -> None:
    parser = argparse.ArgumentParser(description="Fuse a run's adapters and import the model into Ollama.")
    parser.add_argument("run")
    parser.add_argument("--runs-dir", type=Path, default=Path("runs"))
    args = parser.parse_args()
    export(args.runs_dir / args.run)


if __name__ == "__main__":
    main()
