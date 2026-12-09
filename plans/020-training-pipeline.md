# Plan: Training Pipeline

Status: `COMPLETE`

Date: 2026-12-09

## Goal

Add a `model/` directory with a repeatable pipeline that prepares a dataset, LoRA fine-tunes Qwen3.5-4B with `mlx-lm`, and imports the result into Ollama so the dari harness can `/set model` to it. Prove the pipeline end to end on a public smoke-test dataset.

## Out of Scope

- A trading dataset or trading eval suite (deferred until the user can judge trading quality)
- Restoring the eval suites removed on 2026-12-08
- Full fine-tuning, pretraining, RLHF/DPO, or any method other than LoRA
- Training on a cloud GPU or any non-Apple-silicon machine
- A separate market (price forecasting) model
- Changing the harness default model (`DEFAULT_MODEL` stays `llama3.2:3b`)
- Training Qwen4 (mlx-lm has no `qwen4_moe` support yet, and its 31 GB 4-bit base leaves no memory for training)
- Vision inputs: Qwen3.5-4B accepts images, but only text is trained
- Tool-call training examples (see risk 4)
- Hyperparameter search

## Context

- *Initial problem:* the harness is built to improve a local open model at trading (`CLAUDE.md`), but there is no way to change the model itself, only the harness around it.
- *Currently built:* the server talks to Ollama through its Anthropic-compatible API (`Makefile` `SERVER_ENV`) with default model `llama3.2:3b` (`Makefile` `DEFAULT_MODEL`). `make run:eval` and its runner remain, but `evals/README.md` says there are no suites today. CI runs `make check` on `ubuntu-latest` with Go and Bun only (`.github/workflows/check.yml`).
- *Machine:* Apple M4 Max, 48 GB. System Python is 3.9.6, too old for current `mlx-lm`. `uv` is not installed. Ollama is 0.40.18.
- *Missing:* a Python environment, a dataset format, a training step, a way to turn trained weights into an Ollama model, and a check that training changed the model.

## Design

```
 (1) make train:prepare ──downloads──► Hugging Face dataset (smoke test: mlx-community/wikisql)
        model/dari_model/prepare.py ──converts each row of each split to chat messages──►
        model/data/<dataset>/{train,valid,test}.jsonl

 (2) make train:run ──reads──► model/configs/<dataset>.yaml + data/<dataset>/
        mlx_lm.lora ──LoRA-trains──► Qwen/Qwen3.5-4B (bf16, from HF cache)
        ──writes──► model/runs/<run-id>/adapters/

 (3) make train:export RUN=<run-id>
        mlx_lm.fuse ──merges adapters into base──► model/runs/<run-id>/fused/
        modelfile.py ──copies TEMPLATE and PARAMETER from `ollama show <base_ollama> --modelfile`──► Modelfile
        ollama create dari-<run-id> -q <quantize> ──imports──► Ollama

 (4) make train:check RUN=<run-id>
        check.py ──sends test.jsonl prompts to Ollama, base and dari-<run-id>──► exact-match score each
        ──writes──► model/runs/<run-id>/run.json   (commit, config, dataset, losses, scores)

 (5) harness: /set model dari-<run-id>
```

```
model/
  pyproject.toml          uv project; mlx-lm only on darwin; pytest as a dev dependency
  .python-version         3.12
  uv.lock
  README.md               how to run the pipeline, and how to build a dataset
  configs/wikisql.yaml    mlx-lm LoRA config: base model, its Ollama name (base_ollama), quantize, data path, iters, batch size, rank
  dari_model/
    sources.py            registry of datasets: Hugging Face id + row → {"messages": [...]} converter
    prepare.py            downloads each split of a source and writes jsonl
    modelfile.py          base Modelfile text + fused path → new Modelfile text
    check.py              exact-match scoring and the Ollama calls around it
  tests/
  data/                   gitignored
  runs/<run-id>/          run.json committed; adapters/, fused/, Modelfile gitignored
```

- Every dataset is converted to mlx-lm's chat format, one `{"messages": [{"role", "content"}...]}` per line, so training goes through the same Qwen3.5 chat template Ollama applies at inference. Conversations are rendered with thinking disabled, and `train:check` calls Ollama with thinking off, so both sides use the same non-thinking format. Raw `{"text": ...}` training is not used.
- The smoke test turns each wikisql row into a user message (table, columns, question) and an assistant message (the SQL). The base model rarely answers in exactly that form and a trained one should, so `train:check` shows a clear before and after.
- Datasets are code: each has a converter function in `sources.py` registered by name, plus a config in `configs/`. Sources use their own train/valid/test splits; a source without them will add a split step when it arrives. Adding a dataset means adding those two things.
- The pure cores (row conversion, split, Modelfile rendering, scoring) are tested. The I/O shell (downloads, `mlx_lm`, `ollama`) is verified by running the pipeline.
- `run-id` is `<UTC timestamp>-<dataset>`. `run.json` records the harness commit, the config, the dataset name and row counts, final train and validation loss, and the base and trained check scores.

## Pattern

- [Pipes and Filters](https://learn.microsoft.com/en-us/azure/architecture/patterns/pipes-and-filters): prepare → train → export → check are independent stages that pass files, so any one can be rerun alone.
- [MLOps model lifecycle](https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/machine-learning-operations-v2): data preparation, training, registration (Ollama), and evaluation as separate steps, each run recorded.

## Accepted Decisions

- 2026-12-09 - Framework is `mlx-lm`: `native to Apple silicon, LoRA and fuse built in`
- 2026-12-09 - LoRA fine-tune of an existing model, not a market model or pretraining: `changes how the agent behaves in the harness, which is the most direct lever for a small model`
- 2026-12-09 - Smoke-test dataset only; the trading dataset and trading eval suite are deferred: `the user cannot yet judge trading quality; the pipeline is needed first either way`
- 2026-12-09 - Python 3.12 managed by `uv` (installed with Homebrew), pinned in `model/.python-version`: `system Python 3.9 is too old, and uv keeps the version per project without touching the system`
- 2026-12-09 - ~~Base model is `mlx-community/Llama-3.2-3B-Instruct` in bf16~~ (superseded below)
- 2026-12-09 - Base model is `Qwen/Qwen3.5-4B` in bf16 (~9 GB), Ollama name `qwen3.5:4b`: `Qwen is the family the user chose; the 4B trains in minutes, is supported by mlx-lm (qwen3_5), and is Apache 2.0. A bigger base later is a config change`
- 2026-12-09 - The harness default model stays `llama3.2:3b`; Qwen models are tried with `/set model`: `changing the default is a separate decision from building the pipeline`
- 2026-12-09 - Qwen4-35B-A3B is not the training base: `mlx-lm lacks qwen4_moe, and its 4-bit weights (31 GB) leave no room for training on 48 GB`
- 2026-12-09 - Thinking stays on in dari for now; a separate harness plan adds a `thinking` setting: `the setting belongs to the harness's runtime settings (plan 013) and any thinking model needs it, not just trained ones`
- 2026-12-09 - Datasets keep their own train/valid/test splits instead of a seeded resplit: `wikisql already ships 1000/100/100; a splitter is added only when a source needs one`
- 2026-12-09 - Training uses `grad_checkpoint: true` and 200 iterations: `Qwen3.5-4B ran out of GPU memory at batch size 4 without it, trains at about 60 tokens/s, and wikisql validation loss falls below 0.1 within 30 iterations`
- 2026-12-09 - Each run snapshots its config to `runs/<run>/config.yaml`: `export and check read the config the run was trained with, even after configs/ changes`
- 2026-12-09 - ~~Import with `ollama create -q q4_K_M`~~ (superseded below)
- 2026-12-09 - Import into Ollama by fusing, then `ollama create -q <quantize>` with the base model's TEMPLATE, RENDERER, and PARSER; `quantize` in the config matches the base (`nvfp4` for `qwen3.5:4b`): `Ollama 0.40 imports safetensors only as int4, int8, nvfp4, mxfp4, or mxfp8, and matching the base keeps the check a comparison of training alone, with the same chat and tool format as the base`

## Risks

| # | Risk | Severity | Status | Response |
| - | ---- | -------- | ------ | -------- |
| 1 | CI runs on Ubuntu, where `mlx` cannot install, so adding Python tests to `make check` fails CI | `BLOCKING` | `MITIGATED` | `mlx-lm` has a `sys_platform == 'darwin'` marker; tests cover only pure code; CI installs `uv` with `astral-sh/setup-uv` |
| 2 | Training on `{"text"}` rows skips the chat template, so the Ollama model sees prompts in a different format than it was trained on and the training barely shows | `BLOCKING` | `MITIGATED` | every dataset is converted to chat messages in `prepare.py` |
| 3 | `ollama create` cannot import the fused `qwen3_5` safetensors (unsupported architecture, or the vision weights are missing after fuse) | `MINOR` | `MITIGATED` | Ollama imported the fused weights directly as a text-only model (no vision capability), so the fallback was not needed. Fallback kept on record: `mlx_lm.fuse --export-gguf` supports only Llama-family models, so the fallback is llama.cpp's `convert_hf_to_gguf.py` and `FROM` the GGUF file; decided in task 4 by running it |
| 4 | Ollama's model templates can render tool calls differently from the Hugging Face chat template (e.g. `llama3.2:3b` uses `{"name", "parameters"}` JSON); tool-call training data in HF format would teach a format Ollama never produces | `MINOR` | `ACCEPTED` | the smoke test has no tool calls; the trading dataset plan must render tool calls the way the Ollama template does |
| 5 | A run fills the disk: the base model (~9 GB in the HF cache) plus a fused copy per run (~9 GB) | `MINOR` | `MITIGATED` | `fused/` is deleted after `ollama create` succeeds; README notes the HF cache location |
| 6 | Exact match on SQL undercounts correct answers that differ in whitespace or case | `MINOR` | `ACCEPTED` | the check only has to show base vs trained moved, not grade SQL; scoring normalizes case and whitespace |
| 7 | Qwen3.5's chat template has a thinking mode (`enable_thinking`, `<think>` tags); training renders without thinking but Ollama answers with thinking, so prompts and replies differ between training and inference | `MINOR` | `MITIGATED` | render training data with thinking disabled, call Ollama with thinking off in `train:check`, and compare one rendered prompt from each side in task 5 |
| 8 | dari sends no `thinking` setting, so Ollama runs thinking models with thinking on. The wikisql model, trained only on replies without thinking, then writes its whole answer inside the thinking block and returns no text: dari would show an empty reply | `MINOR` | `ACCEPTED` | A follow-up harness plan adds a `thinking` on/off runtime setting; until then `model/README.md` documents the limitation. Ollama 0.40 rejects `PARAMETER think` in a Modelfile, so the exported model cannot default to thinking off. With `"thinking": {"type": "disabled"}` on `/v1/messages` it answers normally |

## Results

Smoke test, run `20261209-191306-wikisql` (`model/runs/20261209-191306-wikisql/run.json`): Qwen3.5-4B, LoRA rank 8 on 16 layers, 200 iterations at batch size 4, about 27k trained tokens in about 25 minutes.

| Model | Final train loss | Final validation loss | wikisql test exact match |
| ----- | ---------------- | --------------------- | ------------------------ |
| `qwen3.5:4b` (base) | | 1.49 (step 1) | 0 / 100 |
| `dari-20261209-191306-wikisql` | 0.046 | 0.034 | 64 / 100 |

The base model answers in prose; the trained model answers with SQL in the dataset's form. Its misses are well-formed queries that pick the wrong column.

## Work Breakdown

| # | Task | Completed |
| - | ---- | --------- |
| 1 | Install `uv`; add the `model/` uv project and gitignore | `YES` |
| 2 | Add `prepare.py` with the wikisql converter and `make train:prepare`; run Python tests in `make check` and CI | `YES` |
| 3 | Add the LoRA config and `make train:run` | `YES` |
| 4 | Add `modelfile.py` and `make train:export` | `YES` |
| 5 | Add `check.py`, `run.json`, and `make train:check`; run the smoke test end to end | `YES` |
| 6 | Write `model/README.md`, including how to build a dataset; link it from the root README | `YES` |
