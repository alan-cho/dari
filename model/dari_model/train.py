import argparse
import shutil
import subprocess
import sys
from datetime import UTC, datetime
from pathlib import Path


def run_id(dataset: str, now: datetime) -> str:
    return f"{now:%Y%m%d-%H%M%S}-{dataset}"


def train(dataset: str, runs_dir: Path, iters: int | None) -> Path:
    run_dir = runs_dir / run_id(dataset, datetime.now(UTC))
    run_dir.mkdir(parents=True)
    config = shutil.copy(f"configs/{dataset}.yaml", run_dir / "config.yaml")
    command = [
        sys.executable, "-u", "-m", "mlx_lm", "lora",
        "--config", str(config),
        "--adapter-path", str(run_dir / "adapters"),
    ]
    if iters is not None:
        command += ["--iters", str(iters)]
    with (run_dir / "train.log").open("w") as log:
        process = subprocess.Popen(command, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        for line in process.stdout:
            sys.stdout.write(line)
            log.write(line)
    if process.wait() != 0:
        sys.exit(f"training failed, see {run_dir / 'train.log'}")
    print(f"run: {run_dir.name}")
    return run_dir


def main() -> None:
    parser = argparse.ArgumentParser(description="LoRA-train the base model on a prepared dataset.")
    parser.add_argument("dataset")
    parser.add_argument("--runs-dir", type=Path, default=Path("runs"))
    parser.add_argument("--iters", type=int)
    args = parser.parse_args()
    train(args.dataset, args.runs_dir, args.iters)


if __name__ == "__main__":
    main()
