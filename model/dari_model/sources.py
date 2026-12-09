import json
from collections.abc import Callable, Iterable
from dataclasses import dataclass

Messages = list[dict[str, str]]

SPLITS = ("train", "valid", "test")


class MalformedRow(ValueError):
    pass


@dataclass(frozen=True)
class Source:
    hf_id: str
    to_messages: Callable[[dict], Messages]


def wikisql_messages(row: dict) -> Messages:
    question, _, answer = row["text"].partition("\nA: ")
    if not question.strip() or not answer.strip():
        raise MalformedRow(f"wikisql row needs a question and an answer: {row['text'][:80]!r}")
    return [
        {"role": "user", "content": question},
        {"role": "assistant", "content": answer},
    ]


SOURCES = {
    "wikisql": Source(hf_id="mlx-community/wikisql", to_messages=wikisql_messages),
}


def to_jsonl(rows: Iterable[dict], to_messages: Callable[[dict], Messages]) -> str:
    return "".join(json.dumps({"messages": to_messages(row)}) + "\n" for row in rows)
