# Recall

[![Release](https://img.shields.io/github/v/release/aleksey925/recall?style=for-the-badge&labelColor=18191D&color=2f80ed)](https://github.com/aleksey925/recall/releases/latest)
[![License](https://img.shields.io/github/license/aleksey925/recall?style=for-the-badge&labelColor=18191D&color=464A54)](LICENSE)
![Go](https://img.shields.io/badge/Go-18191D?style=for-the-badge&logo=go&logoColor=00ADD8)
[![Docker](https://img.shields.io/badge/Docker-18191D?style=for-the-badge&logo=docker&logoColor=2496ED)](#docker)
![PWA](https://img.shields.io/badge/PWA-18191D?style=for-the-badge&logo=pwa&logoColor=A97BFF)

Flashcards with spaced repetition for words of any language, on your phone.

Recall helps you learn words with cards in both directions: from the language
you learn to your own and back. A new word comes back for review in 30 minutes,
then in 3 hours, a day and 5 days; after that the gaps grow faster for easy
words and slower for hard ones. It is made for a phone first, works without a
network, and keeps all words of a few people on one small server of yours.

It ships as one static binary or a Docker image, with one SQLite file for all
data.

## Features

- **Learn new words, review, or both mixed**, with a daily goal of new words
- **Both directions**: after the first good review a word is also asked from
  your language, with typing or a choice of four as other ways to answer;
  turned on later, it asks at once every word that already had a good review
- **Works without a network**: learning, search and the vocabulary open with no
  connection; answers are sent when it is back
- **Fuzzy search** over all words, which ignores accents, case and small typos
- **Categories** of your own, and ready ones for the language you speak that
  you get as your own: 32 Greek topics with Russian translations come with
  Recall, and you can add more as CSV files on the server
- **Import and export** of CSV files in the ReWord format, with a preview and
  rules for words you already have
- **Pictures and examples** for words, with `#highlighted#` parts
- **Fill in a word with AI**: one button puts the word in its dictionary form
  and writes the transcription, the translation and examples; works with
  OpenAI, Claude, Qwen, DeepSeek, Gemini, a local Ollama and other services
- **Pronunciation** with the voices of your device
- **Works like a mobile app**: installable to the home screen, light and dark
  themes
- **Undo** for deletions, imports and answers

## Why Recall

Recall was made to move a vocabulary out of ReWord and keep learning it on a
phone, with the data on a server of one's own and no subscription.

**Compared to Anki.** Anki is a general flashcard tool with many card types,
add-ons and its own sync service. Recall does only vocabulary: a word, its
translation, a transcription, examples and a picture, with both directions made
for you. It runs in a browser, so there is nothing to install on each device.

**When something else fits better.** Recall has no statistics, no streaks, no
card types other than words, no sign-up page (the server owner adds people),
and no editing of the vocabulary without a network.

## Contents

<!-- toc -->

- [Quick start](#quick-start)
- [Installation](#installation)
- [Offline](#offline)
- [Import and export](#import-and-export)
- [Configuration](#configuration)
- [Backups](#backups)
- [Command line](#command-line)
- [License](#license)

<!-- tocstop -->

## Quick start

### Try it on your computer

```
docker run --rm -p 7575:7575 -e AUTH_USERS=alice:alice ghcr.io/aleksey925/recall
```

Open http://127.0.0.1:7575 and sign in as `alice` with the password `alice`.

- `--rm` - the data lives only inside the container and is gone when it stops.
- `AUTH_USERS=alice:alice` - one user with a plain password. Recall warns about
  it in the log; use a hash for real users, see [Users](#users).

### Keep the data

```
mkdir data
h=$(docker run --rm -i ghcr.io/aleksey925/recall hash) && echo "alice:$h" >> data/users
sudo chown -R 1001:1001 data
docker run -d --name recall -p 7575:7575 -v "$PWD/data:/data" \
  -e AUTH_USERS_FILE=/data/users ghcr.io/aleksey925/recall
```

- The second line asks for alice's password: type it after `Password:` and
  press Enter. It adds `alice` to `data/users` with a bcrypt hash of the
  password: `alice:$2a$10$...`. With an empty password nothing is added. Repeat
  it for each person.
- `data/` keeps `recall.db`, the key of sign-in sessions and the daily backups.
  Recall runs as uid 1001, so on Linux the third line gives the folder to that
  user. Without it Recall stops at start with
  `open the database: open /data/recall.db: unable to open database file (14)`.
  The same goes for any folder from the host you mount at `/data`.
- Once the folder belongs to uid 1001, add a person with `sudo tee` and restart
  Recall, which reads `data/users` at start:

  ```
  h=$(docker run --rm -i ghcr.io/aleksey925/recall hash) && echo "bob:$h" | sudo tee -a data/users
  docker restart recall
  ```

[`examples/docker-compose.yml`](examples/docker-compose.yml) runs Recall on a
server: Caddy serves it over HTTPS at your domain, and the users are in
`recall.env` next to it. The container runs with a read-only file system and no
extra rights.

## Installation

### Docker

```
docker pull ghcr.io/aleksey925/recall
```

The image runs as uid 1001, keeps its data in `/data` and listens on port 7575.
A health check calls `/ping`.

### From source

You need [mise](https://mise.jdx.dev): it installs Go, Node and the other tools
in the versions the project uses.

```
git clone https://github.com/aleksey925/recall
cd recall
mise install
make deps
make build
./dist/recall serve --data-dir=./.data --auth.users=alice:alice
```

`make run` does the same with one user, `admin` with the password `admin`.

## Offline

Recall keeps a copy of your words and progress on the device and opens from it,
with or without a network. The copy is made the first time you sign in.

- With no network you can learn, review, search and look through the
  vocabulary. Answers wait on the device and go to the server when the network
  is back; the main screen shows how many are waiting.
- Most settings and the speaker on the study screen change at once, also with
  no network, and go to the server when the network is back.
- Adding, changing or deleting words and categories, import, export, the
  settings I speak, Review mode and Interval to become "Mastered", and signing
  in or out need a network. Those buttons stay visible but do not work offline.
- Offline needs HTTPS, or `localhost` / `127.0.0.1` on your computer: browsers
  run the code that keeps the app on the device only there. Over plain http
  from another address Recall works only with a network, and Menu says so.
- Signing out deletes the copy. If answers are still waiting, Recall asks
  first; settings that are still waiting are lost without a question.

## Import and export

Recall reads and writes CSV files in the ReWord format:

```
"μπορώ";"боро";"мочь"
"ο πατέρας";"о патэрас";"отец";"Ο πατέρας μου είναι γιατρός.";"Мой отец врач."
```

One line per word, no header, `;` between fields, UTF-8. The columns are: the
word, the transcription, the translation, then pairs of an example and its
translation. A file can have up to 20,000 lines and 5 MB.

- **Import** (Vocabulary -> `Import`) shows each line first: new, already in
  your categories, twice in the file, or with an error. For words you already
  have you choose to skip them, use the existing word in this category too,
  update or merge it (it then goes into this category as well), or add them as
  separate words, for all of them or one by one. One Undo takes the whole
  import back.
- **Export** (a category -> `Export to CSV`) writes a category; progress and
  pictures are not in the file.

To make a file with an AI agent, give it the skill in
[`skills/recall-import`](skills/recall-import/SKILL.md), in the open Agent
Skills format: copy the folder into the skills folder of your agent. It knows
the format and how Recall writes a word, its transcription, translation and
examples, and the Greek transcription in Russian letters.

## Configuration

Every setting is a command line flag and an environment variable.

| Variable           | Flag                 | Default                  | Meaning                                                                                                                                                                                                                                                                                  |
| ------------------ | -------------------- | ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `LISTEN`           | `--listen`           | `:7575`                  | address to listen on                                                                                                                                                                                                                                                                     |
| `TRUSTED_PROXY`    | `--trusted-proxy`    | `false`                  | take the user's address from `X-Forwarded-For`, for the limit on wrong passwords; see [Behind a proxy](#behind-a-proxy)                                                                                                                                                                  |
| `DATA_DIR`         | `--data-dir`         | `/data`                  | folder of `recall.db`, the session key and the backups                                                                                                                                                                                                                                   |
| `AUTH_USERS`       | `--auth.users`       | -                        | users as `name:hash`, separated by commas; see [Users](#users)                                                                                                                                                                                                                           |
| `AUTH_USERS_FILE`  | `--auth.users-file`  | -                        | the same in a file, one `name:hash` per line; lines starting with `#` are skipped                                                                                                                                                                                                        |
| `AUTH_SECRET_FILE` | `--auth.secret-file` | `<data dir>/session.key` | key that signs the sign-in cookies; made on the first start with mode 0600                                                                                                                                                                                                               |
| `AUTH_SECURE`      | `--auth.secure`      | `auto`                   | `Secure` flag of the sign-in cookie: `auto` sets it when the request came over HTTPS, `always` always, `never` never                                                                                                                                                                     |
| `AUTH_SESSION_TTL` | `--auth.session-ttl` | `720h`                   | how long a sign-in lasts; it is renewed while you use the app                                                                                                                                                                                                                            |
| `LIBRARY_DIR`      | `--library.dir`      | -                        | folder of more built-in categories, see [Built-in categories](#built-in-categories)                                                                                                                                                                                                      |
| `BACKUP_EVERY`     | `--backup.every`     | `24h`                    | how often to copy the database to `<data dir>/backups`; `0` turns it off                                                                                                                                                                                                                 |
| `BACKUP_KEEP`      | `--backup.keep`      | `7`                      | how many backups to keep                                                                                                                                                                                                                                                                 |
| `AI_PROVIDER`      | `--ai.provider`      | -                        | AI service for the fill-in buttons of the word form: `openai`, `anthropic`, `qwen`, `deepseek`, `gemini`, `mistral`, `xai`, `groq`, `openrouter`, `together`, `fireworks`, `moonshot`, `zhipu`, `ollama`, `lmstudio` or `custom`; empty hides the buttons; see [AI fill-in](#ai-fill-in) |
| `AI_MODEL`         | `--ai.model`         | -                        | model of the service, such as `qwen-plus` or `claude-haiku-5-5`; required with `AI_PROVIDER`                                                                                                                                                                                             |
| `AI_API_KEY`       | `--ai.api-key`       | -                        | API key of the service; not needed for `ollama` and `lmstudio`                                                                                                                                                                                                                           |
| `AI_BASE_URL`      | `--ai.base-url`      | the provider's own       | address of the service's API, up to `/v1`; required for `custom`, any server with the OpenAI chat API                                                                                                                                                                                    |
| `AI_TIMEOUT`       | `--ai.timeout`       | `45s`                    | how long to wait for an answer of the service                                                                                                                                                                                                                                            |
| `AI_PROMPT_DIR`    | `--ai.prompt-dir`    | -                        | folder of your own prompt files for the AI service; a missing or empty folder gets a copy of the built-in ones at start; see [AI fill-in](#ai-fill-in)                                                                                                                                   |

### Users

People are listed in the configuration, not in the database, as `name:hash`.
This command makes a hash from your password:

```
docker run --rm -i ghcr.io/aleksey925/recall hash
```

The password shows on screen as you type it.

A plain password instead of a hash works too, but Recall then writes a warning
to the log: it is visible in `docker inspect` and in the process list.

Docker Compose reads `$` as the start of a variable, and a hash has several of
them. If you do not escape them, Compose changes the hash and the user cannot
sign in. Compose then warns that a variable is not set. Do it like this:

- In an `env_file` or in `.env`, put the whole value in single quotes:

  ```
  AUTH_USERS='alice:$2a$10$...,bob:$2a$10$...'
  ```

  With no quotes or with double quotes, Compose changes the hash. The same is
  true when the Compose file takes the value from `.env`, such as
  `AUTH_USERS=${RECALL_USERS}`.

- In `docker-compose.yml` itself, write every `$` as `$$`:

  ```yaml
  environment:
    AUTH_USERS: alice:$$2a$$10$$...
  ```

- Keep the users in `AUTH_USERS_FILE`: Compose does not read that file.

Removing a user from the list stops them signing in at once; their words stay
until you run `recall purge-user`.

### Behind a proxy

Wrong passwords are limited by the user's address and by the user name: 5 tries
at once, then one every 12 seconds, and after 10 wrong ones a pause of 15
minutes.

If Recall runs behind a reverse proxy (Caddy, nginx, Traefik), set:

- `TRUSTED_PROXY=true` - Recall then takes the user's address from the last
  address in `X-Forwarded-For`. If there is no such header, or its last value
  is not an address, Recall takes the address of the connection. Without it,
  every request comes from the proxy's address, and the limit counts all users
  together: 10 wrong passwords from anyone stop everyone from signing in for 15
  minutes. Set it only behind a proxy that adds the user's address to
  `X-Forwarded-For` itself: Caddy does it with no setup, nginx with
  `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for`. Otherwise
  anyone can put a new address there for each try and guess passwords with no
  limit by address.
- `AUTH_SECURE=always` - if the proxy serves HTTPS. Recall then always marks
  the sign-in cookie `Secure`, and the browser sends it only over HTTPS. With
  `AUTH_SECURE=auto` Recall does this only when the proxy sends
  `X-Forwarded-Proto: https`.

### Built-in categories

Recall comes with 32 built-in categories of Greek words with Russian
translations and the pronunciation in Russian letters, 1062 words in all:
Animals, Food & Drinks, Travel & Transport and others.

At the first start each user picks the language they speak, and can change it
in Settings -> I speak. A user gets an own copy of each built-in category whose
translations are in that language, and can change it as any other own category:
add, edit and delete words, rename or delete the category. A user who speaks
English gets no Greek-Russian categories. A new language adds its categories at
once; the copies of the old one stay. Users who were there before this setting
got Russian.

To add your own built-in categories, put CSV files in `LIBRARY_DIR`, at
`<word language>/<translation language>/<category name>.csv`, such as
`el/ru/Greetings.csv` for Greek words with Russian translations. A folder name
is a language code (`el`, `en`, `pt-BR`). A file right in a language folder,
the layout before this version, is skipped.

The files are read again at every start. A new word in a file goes to everyone
who still has that category; a changed transcription, translation or example
reaches every copy of the word its user has not edited. A word or a category a
user deleted does not come back. A word removed from the file stays, so nobody
loses progress. A file with an error is skipped whole, and the reason is in the
log. A new user gets the copies when they pick their language. When a user
already has a category with the same name, the copy is named "Greetings (2)". A
file removed or renamed on the server does not remove its category: people who
have it keep it, and a new user still gets the old one.

Recall picks the icon of a built-in category by the English words of its name:
`Animals.csv` gets an elephant, `Cafe & Restaurant.csv` a cup of coffee. A
category whose name has no known word shows its first letters instead.

### AI fill-in

If you want the word form to fill in a card for you, set `AI_PROVIDER`,
`AI_MODEL` and, for a cloud service, `AI_API_KEY`:

```
AI_PROVIDER=qwen
AI_MODEL=qwen-plus
AI_API_KEY=sk-...
```

The word form then gets buttons that send the card to this service through the
Recall server. The main button in the word field puts the word in its
dictionary form (`έπινα` becomes `πίνω`, `σπίτι` becomes `το σπίτι`) and fills
in the empty fields: the transcription, the translation and two or three
examples. With only a translation typed in, it finds the word for it (`дом`
gives `το σπίτι`) and fills in the rest. To write a field again, clear it and
press the main button. The button next to New example adds one example. The key
stays on the server; the browser never sees it.

Each request sends the service the card, the names of its categories, the
language you speak (Settings -> I speak), and up to 10 of your words, words of
the same language first, as samples of your style. The translation comes in the
language you speak. A Greek word with Russian translations gets the
transcription of the built-in library, in Russian letters; other words get the
transcription their dictionaries usually give, such as IPA for English.

`anthropic` uses the Claude API; every other provider uses the OpenAI chat API,
so any server that speaks it works with `AI_PROVIDER=custom` and its address in
`AI_BASE_URL`. A local Ollama needs no key:

```
AI_PROVIDER=ollama
AI_MODEL=qwen3
```

When Recall runs in Docker, `localhost` is the container itself: set
`AI_BASE_URL` to the address of Ollama as the container sees it, such as
`http://host.docker.internal:11434/v1`.

To change what the service is told, set `AI_PROMPT_DIR` to a folder. If the
folder is missing or empty, Recall copies the built-in prompt there at start,
so you can edit it; a folder with files is left as it is. The folder has the
layout of the built-in prompt, [`internal/assist`](internal/assist):

- `prompt.md` - the main prompt; it replaces the built-in one whole;
- `rules/<word language>/<translation language>.md`, such as `rules/el/ru.md`,
  for Greek words with Russian translations - the rules of one pair, added
  after the main prompt; an empty file turns off the built-in rules of that
  pair.

A file the folder lacks stays built-in. Recall reads the files at every
request, so a change works without a restart. A copied file stays as it is when
a new version of Recall changes the built-in one: delete the file to use the
built-in one again. The main prompt has to keep asking for one JSON object with
the fields named in `"fill"`: Recall reads the answer that way, and any other
answer shows an error.

If the service fails, the word form shows `Couldn't fill in:` and the reason,
such as `the AI service answered 401: invalid api key`, and the card stays as
it was.

## Backups

Recall copies the database to `<data dir>/backups/recall-<date>.db` once a day
and keeps the last 7 (see `BACKUP_EVERY` and `BACKUP_KEEP`). For a copy right
now, while the server runs:

```
docker exec recall /opt/app/recall backup --to=/data/now.db
```

To restore, stop Recall, put the copy in place of `recall.db` in the data
folder and delete `recall.db-wal` and `recall.db-shm` next to it if they are
there. The copy must belong to uid 1001, as the folder does:
`sudo chown 1001:1001 data/recall.db`. After the start every device loads its
words and progress from the server again by itself. An answer a device kept
offline for a word added after the backup can still land on another word. If a
device shows something wrong, sign out and sign in on it.

Before a new version changes the database, Recall copies it to
`recall.db.pre-<N>` in the data folder. An older version does not start on the
changed database: it stops with
`the database has schema version <N>, newer than this binary knows`. To go back
to the older version, restore this copy as above.

## Command line

```
recall serve                 run the server (the default command of the image)
recall hash                  print a bcrypt hash of the password typed after Password:
recall backup --to=<file>    copy the database while the server runs
recall purge-user <name>     erase the words, categories and answers of a user
recall --version             print the version
```

`backup` and `purge-user` take `--data-dir` (or `DATA_DIR`) like the server.

## License

[MIT](LICENSE)
