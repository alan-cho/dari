import re

ANSI = re.compile(r"\x1b\[[0-9;]*m")
VALID_LOSS = re.compile(r"^\s*\d+\s+val\s+(\d+\.\d+)")
TRAIN_LOSS = re.compile(r"^\s*\d+\s+(\d+\.\d+)\s")


def normalized(text: str) -> str:
    return " ".join(text.split()).casefold()


def exact_matches(expected: list[str], replies: list[str]) -> int:
    return sum(normalized(want) == normalized(got) for want, got in zip(expected, replies, strict=True))


def final_losses(train_log: str) -> dict[str, float | None]:
    losses: dict[str, float | None] = {"train": None, "valid": None}
    for line in re.split(r"[\r\n]", ANSI.sub("", train_log)):
        if match := VALID_LOSS.match(line):
            losses["valid"] = float(match[1])
        if match := TRAIN_LOSS.match(line):
            losses["train"] = float(match[1])
    return losses
