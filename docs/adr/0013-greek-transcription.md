# 13. Greek transcription in Russian letters

Status: accepted.

## Context

A Greek word in the library has a transcription: how it sounds, written for a
Russian speaker. Greek has sounds Russian has no letter for, and the usual
Russian spelling of Greek names hides them: Αθήνα is "Афины", so θ turns into
т, and δ into д. A learner who reads "ватис" for βαθύς learns a wrong sound.

Scripts that turned Greek letters into Russian ones got diphthongs and
exceptions wrong.

## Decision

These rules are for a Greek word with a Russian translation. A Greek word
translated into another language, such as English, gets the usual transcription
of dictionaries (IPA).

The transcription is written in lowercase Russian letters, without stress
marks, with the article of a noun: "то спити". A capital letter only where
Greek has one: names, days, months and holidays ("и Зэфтэра").

Letters:

- θ = ф: βαθύς = вафис, η θάλασσα = и фаласа, ο άνθρωπος = о анфропос;
- δ = з: δέκα = зэка, ο δρόμος = о зромос, η Δευτέρα = и Зэфтэра;
- η, ι, υ, ει, οι = и; ο, ω = о; ου = у;
- ε, αι = э, but е after к, г/й, л, х: και = ке;
- αυ, ευ = ав, эв before a vowel and β, γ, δ, ζ, λ, ρ, μ, ν; аф, эф before θ,
  κ, ξ, π, σ, τ, φ, χ, ψ: το αυγό = то авго, ευχαριστώ = эфхаристо;
- γ before an е or и sound = й; otherwise г;
- μπ, ντ, γκ = б, д, г at the start of a word, мб, нд, нг in the middle: η
  μπάλα = и бала, η λάμπα = и ламба, πέντε = пэндэ, ο μάγκας = о мангас;
  exceptions are written as heard: Πέμπτη = Пэмпти, το χόμπι = то хоби;
- γγ = нг, γχ = нх, τσ = ц, τζ = дз, ξ = кс, ψ = пс;
- σ before μ, β, γ = з: ο κόσμος = о козмос;
- a double consonant is one letter: θάλασσα = фаласа;
- ι that glides into the next vowel = ь: τα παιδιά = та пэзья, ο ήλιος = о
  ильос, το μπάνιο = то баньо; a full syllable ι stays и: η ηλικία = и иликиа;
- a stress on the first vowel of αι, ει, οι, αυ, or a diaeresis, splits the
  pair: το τσάι = то цаи, το ρολόι = то ролои.

A transcription is written by hand, word by word. A script may only list rows
that look wrong; each fix is made by hand.

## Rejected options

- A script that turns Greek letters into Russian ones (tried): it got
  diphthongs and exceptions wrong.
- θ = т, δ = д, as in Russian names: these are other sounds.
- Latin "th" for θ and δ: Latin letters inside Russian text, and θ and δ look
  the same.
- The Greek letter θ inside the Russian word: it cannot be typed on a Russian
  keyboard.
- δ = в, the voiced pair of ф: β is в too, so δρόμος and βρόμος look the same.
- IPA: the people who read it read Russian letters.
- Stress marks: noise for most words; the Greek word already shows the stress.

## Consequences

- Every tool that writes a Greek transcription, by hand or by a model, follows
  these rules.
- A fixed transcription in the library reaches the copies people have not
  edited at the next start (ADR 9).
