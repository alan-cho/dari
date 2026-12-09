KEPT_DIRECTIVES = {"TEMPLATE", "SYSTEM", "RENDERER", "PARSER", "PARAMETER", "MESSAGE"}
BLOCK_QUOTE = '"""'


def open_quote(line: str) -> str | None:
    if line.count(BLOCK_QUOTE) % 2 == 1:
        return BLOCK_QUOTE
    if line.replace(BLOCK_QUOTE, "").count('"') % 2 == 1:
        return '"'
    return None


def directives(modelfile: str) -> list[tuple[str, str]]:
    blocks = []
    lines = iter(modelfile.splitlines())
    for line in lines:
        if not line.strip():
            continue
        block = [line]
        quote = open_quote(line)
        if quote:
            for continuation in lines:
                block.append(continuation)
                if continuation.count(quote) % 2 == 1:
                    break
        blocks.append((line.split(maxsplit=1)[0].upper(), "\n".join(block)))
    return blocks


def derived_modelfile(base_modelfile: str, weights_path: str) -> str:
    kept = [text for name, text in directives(base_modelfile) if name in KEPT_DIRECTIVES]
    return "\n".join([f"FROM {weights_path}", *kept]) + "\n"
