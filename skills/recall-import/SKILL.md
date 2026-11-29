---
name: recall-import
description:
  Make or check a CSV file of words to import into Recall, a flashcard app.
  Covers the file format and how to write each field - the word in its
  dictionary form, the transcription, the translation and the examples - and
  the Greek transcription in Russian letters. Use whenever the user wants a
  word list, a vocabulary, flashcards or a category for Recall, or wants to
  turn a text, a table or a list of words into a Recall import file.
---

# Recall import file

Recall is an app for learning words with flashcards. A user imports a CSV file
into one category. The category has the language of the words, and the user has
one language of translations ("I speak" in Settings).

Before you write, know two languages: the language of the words and the
language of the translations. Take them from the request or from the words the
user gave. If they are not clear, ask.

## The file

```
"το σπίτι";"то спити";"дом";"Μένω σε ένα μικρό #σπίτι#.";"Я живу в маленьком #доме#."
"θέλω";"фэло";"хотеть";"#Θέλω# ένα νερό, παρακαλώ.";"Я #хочу# воды, пожалуйста."
"καλός";"калос";"хороший";"Είναι #καλός# άνθρωπος.";"Он #хороший# человек.";"#Καλή# μέρα!";"#Добрый# день!"
```

- UTF-8, one word per line, no header.
- `;` between fields, every field in double quotes. A `"` inside a field is
  written twice: `""`.
- The columns: 1 the word, 2 the transcription, 3 the translation, then pairs
  of an example and its translation.
- The word and the translation are required. Any other field may be empty
  (`""`). Lines may have a different number of examples.
- No line breaks inside a field.
- Limits: the word and the transcription up to 200 characters, the translation
  and each example up to 500, up to 10 examples a word, up to 20,000 lines and
  5 MB a file.
- Name the file after the category, such as `Animals.csv`: Recall offers the
  file name as the name of a new category.

Recall can also read tabs, a header row, a Markdown table or an Anki export,
but always write the format above: it is what Recall exports, and it is read
the same way every time.

## One word, one line

Recall finds a word the user already has by the word alone, without case,
accent marks, punctuation and a leading article (`ο`, `η`, `το`, `οι`, `τα`,
`the`, `a`, `an`). So `ο σκύλος` and `Σκύλος` are the same word.

- Do not put the same word in a file twice. A word with several meanings is one
  line, with the meanings in its translation and examples.
- A word the user already has is not an error: the import shows it, and the
  user picks to skip, update, merge or add it.

## The word

- The dictionary form. Fix typos and accent marks.
- Lowercase, unless the language always writes it with a capital letter: names,
  and in Greek also days, months and holidays (`η Δευτέρα`, `το Πάσχα`).
- A noun has its definite article: `το σπίτι`, `der Tisch`, `la casa`.
- A word that changes by gender is in the masculine form: `καλός`, not `καλή`.
- A verb is in the dictionary form of its language: in Greek the first person
  singular of the present (`θέλω`, `έρχομαι`), in English the infinitive
  without "to".
- A set phrase stays a phrase: `καλή όρεξη`.
- When the user gives only a translation, write the word it translates: the
  most common one, in the meaning the category suggests. Keep the translation
  as the user wrote it.

## The transcription

How the word sounds, without stress marks, written the way learner's
dictionaries of this language usually write it: IPA in slashes for English
(`/ˈwɔːtə/`), pinyin with tone marks for Chinese (`shuǐ`).

A Greek word with a Russian translation is the exception: its transcription is
in Russian letters by fixed rules, such as θ = ф and δ = з (`η θάλασσα` =
`и фаласа`). Read [references/greek-russian.md](references/greek-russian.md)
before you write one. Write each transcription yourself, word by word: a script
that swaps letters gets the pairs of letters and the exceptions wrong.

## The translation

- The main meaning in the translation language, short.
- Lowercase, unless the translation language writes it with a capital letter.
- In the dictionary form of the translation language: a Russian verb in the
  infinitive (`хотеть`), an adjective in the masculine form (`хороший`).
- Several close meanings are separated by `, `: `красивый, приятный`.

## The examples

- Short, natural sentences in the word's language, each with its translation. A
  sentence starts with a capital letter and ends with `.`, `?` or `!`.
- Together they show the different meanings of the word: usually 2 or 3, more
  when the word has more meanings, at most 10.
- Mark the word in both the sentence and its translation with `#...#`, in the
  form it has there: `Μένω σε ένα μικρό #σπίτι#.` and
  `Я живу в маленьком #доме#.` Recall highlights the marked part. Do not use
  `#` in a sentence for anything else.

## Before you give the file

- Every line has the word and the translation.
- Every field is in quotes, and a `"` inside a field is doubled.
- No word is twice in the file, by the rule in "One word, one line".
- The words follow "The word": dictionary form, lowercase, nouns with the
  article.
- A Greek word with a Russian translation has the transcription by the rules in
  [references/greek-russian.md](references/greek-russian.md).
- No word has more than 10 examples.
- The file is saved in UTF-8.
