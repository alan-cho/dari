import argparse
import json
import os
import subprocess
import urllib.request
from pathlib import Path

import yaml

from dari_model.export import ollama_name
from dari_model.scoring import exact_matches, final_losses

OLLAMA_URL = os.environ.get("OLLAMA_URL", "http://localhost:11434")


def reply(model: str, messages: list[dict[str, str]]) -> str:
    body = {"model": model, "messages": messages, "stream": False, "think": False, "options": {"temperature": 0}}
    request = urllib.request.Request(
        f"{OLLAMA_URL}/api/chat", data=json.dumps(body).encode(), headers={"Content-Type": "application/json"}
    )
    with urllib.request.urlopen(request, timeout=300) as response:
        return json.load(response)["message"]["content"]


def score(model: str, conversations: list[list[dict[str, str]]]) -> dict[str, int]:
    replies = [reply(model, conversation[:-1]) for conversation in conversations]
    expected = [conversation[-1]["content"] for conversation in conversations]
    return {"passed": exact_matches(expected, replies), "total": len(conversations)}


def read_conversations(path: Path) -> list[list[dict[str, str]]]:
    return [json.loads(line)["messages"] for line in path.read_text().splitlines()]


def harness_version() -> dict[str, object]:
    commit = subprocess.run(["git", "rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    status = subprocess.run(["git", "status", "--porcelain"], check=True, capture_output=True, text=True).stdout
    return {"commit": commit, "dirty": bool(status.strip())}


def check(run_dir: Path) -> dict[str, object]:
    config = yaml.safe_load((run_dir / "config.yaml").read_text())
    data = Path(config["data"])
    test = read_conversations(data / "test.jsonl")
    record = {
        "run": run_dir.name,
        "harness": harness_version(),
        "baseModel": config["model"],
        "baseOllama": config["base_ollama"],
        "ollamaModel": ollama_name(run_dir.name),
        "data": str(data),
        "rows": {split: len(read_conversations(data / f"{split}.jsonl")) for split in ("train", "valid", "test")},
        "config": config,
        "loss": final_losses((run_dir / "train.log").read_text()),
        "check": {
            "metric": "exact match on test.jsonl, case and whitespace ignored",
            "base": score(config["base_ollama"], test),
            "trained": score(ollama_name(run_dir.name), test),
        },
    }
    (run_dir / "run.json").write_text(json.dumps(record, indent=2) + "\n")
    return record


def main() -> None:
    parser = argparse.ArgumentParser(description="Score the base and trained models on the test split and record the run.")
    parser.add_argument("run")
    parser.add_argument("--runs-dir", type=Path, default=Path("runs"))
    args = parser.parse_args()
    record = check(args.runs_dir / args.run)
    print(json.dumps({"loss": record["loss"], "check": record["check"]}, indent=2))


if __name__ == "__main__":
    main()
