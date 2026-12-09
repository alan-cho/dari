import argparse
from pathlib import Path

from datasets import load_dataset

from dari_model.sources import SOURCES, SPLITS, to_jsonl


def prepare(name: str, data_dir: Path) -> None:
    source = SOURCES[name]
    out = data_dir / name
    out.mkdir(parents=True, exist_ok=True)
    for split in SPLITS:
        rows = load_dataset(source.hf_id, split=split)
        (out / f"{split}.jsonl").write_text(to_jsonl(rows, source.to_messages))
        print(f"{name}/{split}.jsonl: {len(rows)} conversations")


def main() -> None:
    parser = argparse.ArgumentParser(description="Download a dataset and write it as chat jsonl.")
    parser.add_argument("dataset", choices=sorted(SOURCES))
    parser.add_argument("--data-dir", type=Path, default=Path("data"))
    args = parser.parse_args()
    prepare(args.dataset, args.data_dir)


if __name__ == "__main__":
    main()
