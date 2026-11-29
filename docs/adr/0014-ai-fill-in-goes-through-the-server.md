# 14. AI fill-in goes through the server

Status: accepted.

## Context

The word form gets buttons that ask a language model for the dictionary form of
a word, its transcription, translation and examples. People run different
models: OpenAI, Claude, Qwen, DeepSeek, a local Ollama. The page allows network
requests only to its own server (`connect-src 'self'`).

## Decision

- The browser sends the card to `POST /api/assist`; the server adds up to 10 of
  the user's words as samples and the rules of the language, calls the model
  and returns only the asked fields, checked against the limits of a word.
- One service and one API key for the whole server, in `AI_*` settings. With no
  provider the route is missing and `/api/me` says `assist: false`, so the
  buttons do not show.
- Two protocols cover the providers: the OpenAI chat API for every provider but
  one, the Claude Messages API for `anthropic`. A provider is a base URL and a
  protocol; `custom` takes any base URL.
- Plain HTTP calls, no provider SDK. The model is asked for a JSON object in
  the prompt; the answer is read from the first `{` to the last `}`, after
  `<think>` blocks are dropped.
- The prompt is built in, and a folder in `AI_PROMPT_DIR` can replace the main
  prompt or the rules of a language file by file, read at every request.
- The answer never saves anything: the form fills its fields, and the word is
  saved by Save as before.

## Rejected options

- The browser calls the model: the key would sit in every browser, and the
  content security policy would have to allow outside hosts.
- A key per user in Settings: a table, a form and secrets in the database for a
  server that a few people share.
- A provider SDK each: more vendored code, and still a different shape per
  provider; two small adapters do the same job.
- A structured output mode (`response_format`, `output_config.format`): not
  every OpenAI-compatible server takes it, and some refuse the request.

## Consequences

- A model that wraps the JSON in text or a code block still works; one that
  answers with no JSON object gives an error toast.
- A provider with neither protocol, such as GigaChat, needs a third adapter.
