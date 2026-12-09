# model

Fine-tunes an open model with LoRA on Apple silicon, then imports it into Ollama so dari can use it.

## Requirements

- An Apple silicon Mac. Training uses [mlx-lm](https://github.com/ml-explore/mlx-lm), which runs only there.
- [uv](https://docs.astral.sh/uv) (`brew install uv`). uv installs the Python version in `.python-version` (3.12) for this folder only.
- Ollama, as for the rest of dari.

`uv sync` in this folder installs everything. The `make` targets below run it for you.

## Pipeline

Run from the repository root:

| Step | Command | Reads | Writes |
| ---- | ------- | ----- | ------ |
| 1. Prepare | `make train:prepare DATASET=wikisql` | a Hugging Face dataset | `data/<dataset>/{train,valid,test}.jsonl` |
| 2. Train | `make train:run DATASET=wikisql` | `configs/<dataset>.yaml`, `data/<dataset>/` | `runs/<run>/` with `adapters/`, `config.yaml`, `train.log` |
| 3. Export | `make train:export RUN=<run>` | `runs/<run>/` | the Ollama model `dari-<run>` |
| 4. Check | `make train:check RUN=<run>` | `data/<dataset>/test.jsonl`, both models in Ollama | `runs/<run>/run.json` |

Then use the model in dari: `/set model dari-<run>`.

**Thinking models:** dari does not yet turn thinking off, and Ollama turns it on by default for Qwen3.5. A model trained only on replies without thinking, like the wikisql one, then writes its whole answer inside the thinking block, and dari shows an empty reply. `make train:check` turns thinking off, so its scores are not affected. A harness setting for thinking is planned.

- `<run>` is `<UTC timestamp>-<dataset>`, printed at the end of training.
- `TRAIN_FLAGS` passes flags to training, for example `make train:run TRAIN_FLAGS='--iters 20'` for a quick trial.
- Export merges the adapter into a full copy of the base model, quantizes it as the config's `quantize` says, and copies the base model's chat template, renderer, and sampling parameters from `ollama show <base_ollama> --modelfile`. It deletes the full copy afterwards.
- Check asks both the base model and the trained model every test question, with thinking off and temperature 0, and counts exact matches. `run.json` is committed; everything else in `runs/` and `data/` is ignored by git.

### Disk and memory

- The base model is downloaded once to `~/.cache/huggingface` (about 9 GB for Qwen3.5-4B).
- Export briefly needs another full copy (about 9 GB), and the Ollama model takes about 3 GB.
- Training Qwen3.5-4B at batch size 4 runs out of GPU memory unless `grad_checkpoint` is on, as it is in the configs. Expect about 60 tokens/s.

## Config

`configs/<dataset>.yaml` is an [mlx-lm LoRA config](https://github.com/ml-explore/mlx-lm/blob/main/mlx_lm/LORA.md) plus one key of ours:

- `model`: the Hugging Face model to train.
- `base_ollama`: the same model's name in Ollama, whose template and parameters the exported model reuses. It must be the same model family as `model`.
- `quantize`: how Ollama stores the exported model: `int4`, `int8`, `nvfp4`, `mxfp4`, or `mxfp8`. Use the base model's own quantization (`ollama show <base_ollama>`) so the check compares training alone.
- `mask_prompt: true`: only the assistant's replies count towards the loss, so the model learns to answer, not to repeat questions.

To train a different base, change `model` and `base_ollama` together.

## Building a dataset

A dataset is a file of example conversations, each one showing the behavior you want. Training nudges the model to reply the way the examples do. The pipeline turns raw material into that file in four stages:

1. **Collect.** Get raw material:
   - your own dari conversations, where the model did well or where you correct what it did;
   - a public dataset on Hugging Face;
   - examples written by a larger model, such as a ~30B model in Ollama acting as a "teacher" for the smaller one. Check the teacher's license allows training on its outputs.
2. **Convert.** Turn each item into one line of `{"messages": [{"role": "user", "content": ...}, {"role": "assistant", "content": ...}]}`. Add a function for it in `dari_model/sources.py` and register it in `SOURCES`, as `wikisql_messages` does. A conversation can have a system message first and several turns.
3. **Filter.** Drop examples you would not want the model to copy. Prefer rules a program can check, such as "the reply calls a tool that exists" or "the order is within the cap", over judgment calls. Raise `MalformedRow` for rows that cannot be converted, so problems stop the run instead of slipping through.
4. **Split.** Keep a validation set (watched during training) and a test set (scored afterwards) that the model never trains on. Without them you cannot tell learning from memorizing.

Guidelines:

- **Quality beats quantity.** A few hundred clean, consistent examples teach more than tens of thousands of noisy ones, because the model copies the noise too.
- **Teach the process, not lucky outcomes.** For trading, an example where the model fetched data, tested an idea, and sized an order sensibly is good even if the trade lost money. Examples chosen because the trade made money mostly teach luck.
- **Match how dari talks to the model.** Use the same system prompt, tool names, and tool output shapes the harness sends. Tool calls must be written in the format Ollama's template for the base model renders them in, or the model learns a format it never sees in dari.
- **Keep it varied.** Cover different symbols, market conditions, and requests, so the model learns the skill rather than memorizing a few cases.
- **Look at the data.** Read 20 random examples before training. Most dataset bugs are visible to the eye.

The bundled `wikisql` dataset (questions about a table, answered with SQL) only proves the pipeline works: the base model answers in prose, and a trained model answers with the SQL.
