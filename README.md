# Authorial Writing Agent

An experimental AI-assisted writing system designed to help transform my own ideas into articles while preserving my authorial voice.

The goal is not to create an AI that decides what I think.

The goal is to build a system that helps me express what I already think in a consistent, recognizable writing style.

## Motivation

Writing with generative AI is fast, but it often introduces a recognizable generic tone:

- overly polished transitions;
- artificial hooks;
- repetitive rhetorical patterns;
- exaggerated conclusions;
- generic motivational language;
- arguments that sound plausible but are not necessarily mine.

This project explores a different approach.

Instead of asking a model to "write like me" based on a vague prompt, the system is being built around:

- a curated corpus of my own writing;
- structured metadata;
- an explicit `STYLE.md`;
- retrieval of relevant writing samples;
- evaluation of generated drafts;
- comparison between AI-generated and human-edited versions;
- continuous refinement of the writing profile.

## Core Principle

The author remains responsible for:

- the thesis;
- opinions;
- factual context;
- personal experiences;
- conclusions;
- convictions.

The system may help with:

- structure;
- clarity;
- organization;
- wording;
- retrieving relevant examples;
- identifying weak reasoning;
- reducing repetition;
- evaluating style consistency.

It must not manufacture an opinion simply because a similar one appears in the corpus.

## Current Status

The [Writer CLI](cmd/writer/main.go) generates Markdown drafts through the OpenAI Responses API, prints them in the terminal, and saves them in `output/`. The CLI reads the model from the runtime environment. To change the topic, edit [the example request](examples/draft_request_001.json). The CLI currently uses a fixed request path.

Not implemented yet:

- embeddings;
- vector store;
- RAG;
- Critic agent;
- Rewriter agent;
- automated evaluation;
- feedback loop;
- a project REST API;
- graphical user interface.

## Local development

Use Go 1.27.2 or later and run the following commands from the repository root.

### Generate a draft

Run this command from the repository root in an already configured session. Each run sends the request, writing instructions, style profile, and two full writing samples to OpenAI and may incur charges.

```sh
go run ./cmd/writer
```

No output redirection is needed. On the first successful run in a clean workspace, the CLI creates the following files.

```text
output/
├── draft-001.md
└── .last-draft
```

The article goes to standard output. After saving, the CLI prints the file path to standard error using the operating system's path separator.

```text
Draft saved to output/draft-001.md
```

Files start at `output/draft-001.md` and increment through `draft-999.md`. **The next run overwrites `draft-001.md`, then `draft-002.md`, and so on.** Keep a separate copy of drafts you want to preserve. The file `output/.last-draft` tracks the sequence between runs. If it is missing, numbering resumes from the highest existing draft number. Run one generation at a time per directory.

Git ignores `generated_draft.md` and `generated_prompt.md` at the repository root and the `output/` directory.

### How the Writer works

The CLI loads [the example request](examples/draft_request_001.json), validates the runtime configuration, and injects the [OpenAI client](internal/llm/openai_client.go) into [`GenerateDraftUseCase.Execute`](internal/writer/use_case.go). It sets a three-minute context timeout for the following steps.

1. Validate the request with `request.Validate()`.
2. Use [`prompt.LoadWritingContext`](internal/prompt/context_loader.go) to read the [instructions](prompts/writer.md), [style profile](style/STYLE.md), and two samples in the order selected in `main.go` — [the cloud article](corpus/article-001-cloud.md) followed by [the Clean Code article](corpus/article-004-favorite-clean-code-chapter.md).
3. Use [`prompt.BuildPrompt`](internal/prompt/prompt_builder.go) to render [`writer.tmpl`](prompts/writer.tmpl) with Go's `text/template` package.
4. Pass the caller's context and rendered prompt to [`llm.Client.Generate`](internal/llm/client.go) and return the draft to the CLI for printing and saving.

The CLI prints the article, calls [`output.NextDraftPath`](internal/output/draft_saver.go) to select the next filename, and passes the article and full path to `output.SaveDraft`. The counter advances only after the file is written.

The use case stops at the first failure and wraps the original error with the step name. The OpenAI client accepts only completed responses with nonblank text. If the CLI saves the draft but fails to update the counter, it reports the saved path and exits with an error.

The OpenAI client explicitly sends `store: false` to disable response storage for later retrieval. Other API data retention policies may still apply.

### Tests and static analysis

```sh
go test -count=1 -covermode=atomic -cover ./...
go vet ./...
```

The suite makes no live generation requests. To run only the [Writer integration test](internal/writer/integration_test.go), use the following command.

```sh
go test -count=1 -v -run '^TestWriterEndToEnd$' ./internal/writer
```

The test loads the same JSON request, instructions, style profile, samples, and template as the CLI. It calls the use case with [`FakeClient`](internal/llm/fake_client.go), saves `draft-001.md` in a temporary directory, and verifies the exact Markdown content. It leaves the local drafts and counter untouched.

The suite also covers request validation, sample ordering, empty sample lists, and template rendering.

- [Use case tests](internal/writer/use_case_test.go) check prompt and context forwarding, call counts, cancellation, and error propagation.
- [Fake client tests](internal/llm/fake_client_test.go) check expired deadlines and error precedence.
- [OpenAI client tests](internal/llm/openai_client_test.go) use a local HTTPS server to check request parameters, response handling, and API errors.
- [Draft saver tests](internal/output/draft_saver_test.go) check file contents, numbering, rollover, invalid counters, and filesystem errors.

### Draft requests

[`input.LoadDraftRequest(path)`](internal/input/draft_request_loader.go) reads a JSON file into an [`article.DraftRequest`](internal/article/draft_request.go). The sample asks for an article in Brazilian Portuguese about managing technical debt.

Read and decode errors include the file path and wrap the original error. The loader only decodes the request. For example, `{}` loads successfully, then fails validation in `Execute` with `validate draft request: topic is required`.

| JSON field | Type | Required | Accepted values |
| --- | --- | --- | --- |
| `topic` | string | Yes | A nonblank subject |
| `thesis` | string | Yes | A nonblank statement of the author's argument |
| `context` | array of strings | No | Background information |
| `notes` | array of strings | No | Points the author wants to cover |
| `format` | string | Yes | `article` or `linkedin_post` |
| `language` | string | Yes | `pt-BR`, `en-US`, or `es-ES` |

`Validate()` returns the first error it finds. Format and language must match exactly. Errors for these fields include the value provided.

## Repository Structure

The CLI coordinates input and output. The `writer` package orchestrates generation and depends on `article`, `prompt`, and `llm`.

| Package | Responsibility |
| --- | --- |
| `article` | Define and validate draft requests. |
| `input` | Read and decode JSON requests. |
| `prompt` | Assemble the [writing context](internal/prompt/writing_context.go) and render the prompt. |
| `writer` | Validate the request, build the prompt, and call the injected client. |
| `output` | Select the next draft path, save Markdown, and track numbering. |
| `llm` | Define the client interface and provide fake and OpenAI implementations. |

```text
authorial-writing-agent/
├── .gitignore
├── cmd/writer/main.go
├── corpus/
│   ├── article-001-cloud.md
│   ├── article-002-mmm.md
│   ├── article-003-it-certifications.md
│   ├── article-004-favorite-clean-code-chapter.md
│   ├── article-005-swe-first-opportunity-in-2026.md
│   ├── article-006-leading-while-autistic.md
│   ├── post-001-presenting-pert-project.md
│   ├── post-002-architectural-kata-project.md
│   └── metadata.json
│
├── examples/
│   └── draft_request_001.json
├── internal/
│   ├── article/
│   │   ├── draft_request.go
│   │   └── draft_request_test.go
│   ├── input/
│   │   ├── draft_request_loader.go
│   │   └── draft_request_loader_test.go
│   ├── llm/
│   │   ├── client.go
│   │   ├── fake_client.go
│   │   ├── fake_client_test.go
│   │   ├── openai_client.go
│   │   └── openai_client_test.go
│   ├── output/
│   │   ├── draft_saver.go
│   │   └── draft_saver_test.go
│   ├── prompt/
│   │   ├── context_loader.go
│   │   ├── context_loader_test.go
│   │   ├── prompt_builder.go
│   │   ├── prompt_builder_test.go
│   │   └── writing_context.go
│   └── writer/
│       ├── integration_test.go
│       ├── use_case.go
│       └── use_case_test.go
├── prompts/
│   ├── writer.md
│   └── writer.tmpl
├── style/
│   └── STYLE.md
├── go.mod
├── go.sum
└── README.md
```

Planned directories include:

```text
evals/
feedback/
scripts/
```

## Corpus

The corpus contains six articles and two LinkedIn posts. The CLI uses two explicitly selected articles. It does not read metadata or rank samples at runtime.

Each text is stored as Markdown and referenced by `metadata.json`.

Example:

```json
{
  "id": "article-005",
  "file": "article-005-swe-first-opportunity-in-2026.md",
  "year": 2026,
  "type": "career",
  "format": "article",
  "quality": "good",
  "topics": [
    "software engineering",
    "career development",
    "artificial intelligence"
  ]
}
```

### Metadata

#### `type`

Describes the main nature of the content.

Current domain:

```text
technical
leadership
career
opinion
personal
```

#### `format`

Describes the writing format.

Examples:

```text
article
linkedin_post
```

#### `quality`

Describes how strongly a text should influence the authorial profile.

Current domain:

```text
canonical
good
legacy
```

- `canonical`: strong representation of the current desired style;
- `good`: useful reference, but not a primary stylistic model;
- `legacy`: older writing that still has value but should receive less influence.

#### `topics`

Describes what the text is about.

Unlike `type`, topics are intentionally open-ended.

## STYLE.md

`style/STYLE.md` is the explicit representation of recurring patterns extracted from the corpus.

It describes characteristics such as:

- tone;
- reasoning structure;
- sentence rhythm;
- level of formality;
- use of technical examples;
- use of personal experience;
- preferred article structure;
- rhetorical questions;
- strong claims and caveats;
- anti-patterns associated with generic AI-generated writing.

An important principle is that the style profile should be derived from repeated patterns in the corpus rather than from assumptions about how I think I write.

## Planned Architecture

The long-term writing flow is expected to look like this:

```text
Topic + Thesis + Notes + Current Context
                |
                v
          Corpus Retrieval
                |
                v
              RAG
                |
                v
           STYLE.md
                |
                v
             Writer
                |
                v
              Draft
                |
                v
             Critic
                |
                v
            Rewriter
                |
                v
        Human Review / Edit
                |
                v
         Final / Published Text
```

## RAG

RAG stands for Retrieval-Augmented Generation.

Instead of sending the entire corpus to the model every time, the system will:

1. receive the topic, thesis, and current context;
2. search the corpus for semantically relevant writing samples;
3. retrieve the most useful excerpts;
4. provide them to the Writer together with `STYLE.md`;
5. generate the draft using those examples as stylistic context.

The corpus teaches through examples.

`STYLE.md` teaches through explicit rules.

They serve different purposes.

## Feedback Loop

The system is also intended to learn from the difference between what the AI generates and what I actually keep.

Planned flow:

```text
Generated Draft
      +
Human Final Version
      |
      v
 Editorial Diff
      |
      v
Recurring Patterns
      |
      +--------------------+
      |                    |
      v                    v
Update Corpus      Suggest STYLE.md Changes
```

A published or accepted article can become a new corpus example.

Repeated editorial corrections may eventually suggest new rules for `STYLE.md`.

The system should not modify `STYLE.md` autonomously.

Human approval remains required.

## Authorial Safety

The system should preserve authenticity without introducing unnecessary personal exposure or inventing sensitive context.

It should:

- avoid fabricating personal experiences;
- avoid turning inferred traits into explicit personal claims;
- avoid exposing unnecessary sensitive details;
- distinguish individual experience from general claims;
- preserve user-provided boundaries;
- keep factual context separate from stylistic imitation.

Authenticity should not require unlimited disclosure.

## Development Roadmap

The project is being built incrementally.

### Phase 1 — Corpus

- create repository;
- select representative texts;
- convert texts to Markdown;
- create metadata.

### Phase 2 — Style Profile

- identify recurring authorial patterns;
- create `STYLE.md`;
- document anti-patterns.

### Phase 3 — Manual Writer MVP

Input:

```text
topic
thesis
context
notes
format
language
```

Context:

```text
STYLE.md
+
manually selected corpus examples
```

Output:

```text
Markdown draft
```

The purpose of this phase is to validate whether the style model works before adding infrastructure.

### Writer MVP automation

- [x] Define the draft request in Go and add a sample JSON file.
- [x] Load the request from disk and test success and error cases.
- [x] Validate required fields, supported formats, and languages.
- [x] Document the Writer instructions in `prompts/writer.md`.
- [x] Load the instructions, style profile, and selected samples into a [`prompt.WritingContext`](internal/prompt/writing_context.go).
- [x] Render the prompt with `writer.tmpl` and test the result.
- [x] Define the LLM client interface and test a fake implementation.
- [x] Orchestrate validation, context loading, prompt rendering, and generation in `GenerateDraftUseCase`.
- [x] Implement the OpenAI Responses API client and test it against a local HTTPS server.
- [x] Enable live generation in the CLI and verify a model-generated draft.
- [x] Save generated Markdown drafts automatically in `output/`.
- [x] Verify the workflow from JSON input to saved Markdown with a fake client.

### Phase 4 — Evaluation

- create controlled writing cases;
- compare generated texts with expected authorial characteristics;
- define qualitative style metrics.

### Phase 5 — RAG

- generate embeddings;
- create vector store;
- implement semantic retrieval;
- add metadata-aware retrieval.

### Phase 6 — Writer / Critic / Rewriter

Implement a pipeline where:

```text
Writer -> Critic -> Rewriter
```

Each stage has a separate responsibility.

### Phase 7 — Learning Loop

- persist human-edited versions;
- generate editorial diffs;
- identify recurring corrections;
- propose improvements to `STYLE.md`.

### Phase 8 — Productization

Possible future additions:

- Go backend;
- REST API;
- article workspace;
- style score;
- corpus management;
- review interface.

## Possible API

A future endpoint may look like:

```http
POST /articles/draft
```

Example input:

```json
{
  "topic": "AI-assisted software development",
  "thesis": "AI can accelerate implementation, but engineering judgment remains essential.",
  "context": [
    "More engineering teams are adopting coding agents",
    "Generated code still requires review and contextual validation"
  ],
  "notes": [
    "Fundamentals matter",
    "Product context matters",
    "Good prompts depend on good technical judgment"
  ],
  "format": "article",
  "language": "pt-BR"
}
```

## Technology Direction

The Writer uses Go, its standard library, and the official OpenAI Go SDK. Future work may explore:

- embeddings;
- vector search;
- RAG;
- prompt engineering;
- evaluation;
- feedback loops;
- domain-oriented architecture.

The exact infrastructure is intentionally not fixed yet.

The objective is to introduce complexity only when the previous stage has already demonstrated value.

## Philosophy

This project follows one central principle:

> The model should help write the article, not invent the author.

The ideal workflow starts with something like:

```text
Thesis:
Producing code is becoming cheaper with AI.

Context:
Junior engineering roles are increasingly competitive.

Arguments:
- fundamentals matter;
- product understanding matters;
- AI output still needs judgment.
```

And produces a draft that feels consistent with the author's existing writing without replacing the original thought process.

## License

This is currently a personal experimental project.

Licensing decisions may change as the implementation evolves.
