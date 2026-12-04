# CLAUDE.md

## Project

`dari` is a from-scratch **LLM agent harness written in Go**. The main goal of this harness is to build a bespoke harness that improves the agent's performance. The overall structure of this harness needs to be light, with simple, but necessary features or infrastructure to give the model flexibility, while providing support for making the best decisions. The main purpose of this harness is to build trading strategies upon agent execution, thus the harness should build towards improving performance in that regard.

The harness targets open-source models served through Ollama, not frontier models. Run evals against the local open-source model, and leave out API features that only frontier models need (such as signed `thinking` blocks) unless open models need them too.

## Code Style

Modular, pure functions are most preferred. Never comment, if they are not maintained they are misleading. Rather, the code must be explicit and clear to be self-documenting. Before implementing a new solution, consider existing patterns within the repository to either refactor or follow an intended design. 

## Architectural Design

Whenever there is an opportunity to implement or refactor code into a popular system design, then always propose relevant architectural designs when applicable. Prioritize systems that can be explained from reliable sources like: [https://learn.microsoft.com/en-us/azure/architecture/](https://learn.microsoft.com/en-us/azure/architecture/). The domain is irrelevant, if the design pattern is suitable for the specific use-case, propose it. This can range from APIs, databases, software design, etc.

## Project Structure

TBD

## Development Workflow

Every feature, refactor, or fix follows the `implement` skill (`.claude/skills/implement/SKILL.md`). Load it before making code changes.

## Documentation

Plans will live with `/plans` directory. It contains architectural or implementation decisions over various features that are added to the repository. When implementing a feature, refer to the `/plans` directory to search for an already decided design. Especially if it is explicitly mentioned by the user. Once all the work listed under `WORK BREAKDOWN` are completed, then mark the plan's status as `COMPLETE`.

Project facts, decisions, and preferences belong in this file, the README, or a plan, not in an agent's private memory. 