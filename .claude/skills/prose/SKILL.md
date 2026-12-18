---
name: prose
description: >-
  Edit prose so it reads like a careful human expert wrote it, removing LLM-isms
  while preserving every fact.
when_to_use: >-
  Use when the user asks to check writing for LLM-isms or to make it sound less
  machine-written, whether a named file, a PR description, or the prose this
  session wrote, and before posting a PR description or document you drafted for
  them.
argument-hint: '[file | PR number | URL | "quoted text"]'
---

## Review Prose

Edit the text so it reads like a careful human expert wrote it. The reader is
technical and short on time, so every sentence has to carry information. Delete
a sentence that only announces, restates, or emphasises.

Preserve every fact, claim, number, and technical term, and do not add content.
Leave code blocks, commands, quotes, and verbatim records such as meeting
transcripts untouched.

Every bullet in the three "to Fix" sections is a pattern to find and remove,
followed by what to write instead. Real before and after pairs for each are in
`examples/before-after.md`.

### Scope

- A file, PR number, or URL in the arguments means review that text.
- A directory means every Markdown file under it, except templates and
  generated files such as `terraform-docs` output.
- Quoted text in the arguments means find it and review the paragraph around it.
- No arguments means review the prose this session wrote or edited, such as PR
  descriptions, Markdown files, commit subjects, and comments in the branch
  diff.

<!-- vale off -->
### Wording to Fix

- Stock vocabulary such as delve, leverage, robust, seamless, crucial, pivotal,
  comprehensive, nuanced, landscape, realm, tapestry, testament, foster,
  underscore, navigate (figurative), streamline, unlock, and elevate. Use the
  plain word.
- Intensifiers and sincerity markers such as really, truly, genuinely,
  honestly, simply, incredibly, and very. Delete them.
- Throat-clearing such as "It's worth noting that", "Here's the thing", "When
  it comes to", and "A few things that should help". Delete it and open with
  the content.
- Stacked hedges such as "may potentially" and "can often help to". Hedge once,
  where the uncertainty is real, and say what it is.
- An action verb followed by "no", "nothing", or "none of", as in "registers no
  routes" or "uses none of the backoff". Write the plain negative ("doesn't
  register any routes") or the positive ("takes effect without a restart").
- "Only" after a verb to imply what the subject leaves out, as in "would be
  using the library only to send the request". Say what it does and what it
  leaves out ("would keep its own retries and share the code that sends the
  request").
- A made-up label for something that has a name, as in "the kind of account"
  for a field called `userIdentityType`. Use the name the code or the API uses.

### Sentences to Fix

- Contrast against something nobody claimed, as in "It's not X, it's Y" or
  "errors rather than wrong output". Split across two sentences it is the same
  pattern, as in "AI doesn't create new practices. It removes the excuse for
  skipping the old ones." or "Speed was never the problem. Trust was." State Y
  directly, and state it once. A document that makes the same inversion in
  several sections is restating its thesis each time.
- Pseudo-clefts that stage a reveal, as in "The economics are what changed" or
  "Writing code was never what limited the org". Make the subject the subject
  ("The economics changed").
- A justification that rules out an alternative the reader was never shown.
  Introduce the alternative and then give the reasons, or delete the
  justification.
- "Noun phrase, which..." clauses. Split them into two sentences.
- Reflexive groups of three. Keep the number of items the content has.
- Rhetorical questions answered at once ("The result? ..."). State the answer.
- Colon or dash reveals used for drama, and short quotable lines that close a
  paragraph by restating it. State the point plainly, and delete the
  restatement.
- Em dashes. Use commas, parentheses, or two sentences, and do not swap them
  all for semicolons.
- Repetitive structure, such as sentences of the same length and rhythm,
  sibling bullets that open the same way, or two parallel "never" clauses in
  one sentence. Vary the sentences, and keep each one a full sentence.
- A thing that acts with nothing said about what it acts on, as in "the account
  type decides alone". Say what happens to what ("every directory account
  counts as in the tenant").

### Structure to Fix

- Openers that restate the topic or praise the question, and closers that
  summarise, offer further help, or ask a follow-up. Delete them.
- Headings and table column headers that sound like a guide, such as "How to
  read this", "What the service does", or a column headed "What it adds", and
  generic slots such as "Core Idea" or "The Problem". Use a plain label that
  names the topic ("Commits", "Behaviour", "Factory Assumptions"). Keep a
  template's headings verbatim, even when they sound like a guide, and do not
  add headings to short sections.
- A list introduced by a fragment and a colon, such as "Benefits:", "Key
  points:", or "Pass 1, declarations:". A colon may introduce a list only when
  the intro is a complete sentence with its own subject and verb, as in "The
  analyser runs two passes:". Rewrite the fragment as that sentence, or fold
  the list into the paragraph.
- Bullets that fragment connected reasoning. Convert them to prose, and keep
  lists for parallel items a reader scans.
- Bullets that start with a bold label and colon. Write a sentence that names
  its subject.
- Bullets that open with a short sentence the next one has to explain, as in
  "Grant what's true. Agents produce a lot of working code." The first
  sentence is a label without the bold. Fold it into one sentence that says
  the thing ("Concede that agents produce a lot of working code"). When every
  sibling has this shape, check whether the list is one argument that belongs
  in a paragraph.
- Bold scattered for emphasis. Remove it, except on terms a reader would scan
  for.
- Emoji, and tables for content that isn't tabular. Remove the emoji, and write
  the table's content as prose or a list.
- History of how the branch got here, and the names of people, in a PR
  description. Describe what the branch introduces as it stands.
<!-- vale on -->

### Steps

1. Edit a file in place. For a PR number or URL, write
   `gh pr view <n> --json body -q .body` to `draft.md` in the scratchpad and
   edit that. For more than five files, split them into batches of about 10k to
   20k words, one folder each where possible, and give each batch to the
   `prose-reviewer` agent. Merge the reports, then handle what crosses batches,
   such as a heading one batch renamed that another links to.
2. Scan for candidates and read each hit in context, because a hit is a
   candidate and not a verdict. `<file>` is the file or `draft.md`.

   ```sh
   grep -nE ':$|, which|rather than|instead of|not just|\b(no|nothing|never|none|only)\b|—|\*\*' <file>
   grep -niwE 'delve|leverage|robust|seamless|crucial|pivotal|comprehensive|nuanced|landscape|realm|tapestry|testament|foster|underscore|navigate|streamline|unlock|elevate|really|truly|genuinely|honestly|simply|incredibly|very|worth noting' <file>
   grep -nE '^#|^\|' <file>
   ```

3. Read the whole text as well. Groups of three, repetitive structure, unseen
   alternatives, made-up labels, things that act on nothing, and most contrast
   framing don't show up in the scan.
4. Fix each finding, then run the scan again and reread every line you changed.
5. For a PR number or URL, run `gh pr edit <n> --body-file draft.md`, then
   diff `gh pr view` against the draft to confirm it landed. A draft file passed
   as the argument stays unpublished, because the caller publishes it.
6. Report the fixes grouped by pattern. List separately each sentence whose
   claim shifted and each hit you kept, with the reason. Report a pattern that
   recurs across files once, with a count and two or three line references.

<!-- vale Plain.VerbNo = NO -->
<!-- vale Plain.NotClause = NO -->
<!-- vale Plain.Semicolon = NO -->
### Gotchas

- Do not replace a removed pattern with its nearest equivalent. Fragment list
  intros turned into subheadings, em dashes turned into semicolons, a "which"
  clause turned into "; it", and full sentences cut to labels or noun phrases
  ("1. Meaning.", "One `main`.") each swap one tic for another.
- Cover the second sentence of a two-sentence bullet. If the first still says
  something on its own, as in "Indent with spaces. Do not use tabs." or "Review
  is the scarce resource. Route work by risk.", keep the bullet.
- Rewording a negative can change the claim. "Knows nothing about the core" and
  "doesn't import anything from the core" say different things, so list each
  shift for the user to check.
- A "not X" that warns about a mistake a reader could make is information, as
  in "the directory id, not a domain name". Keep it.
- An "only" that states a condition is information, as in "tries again only if
  the failure is retryable". Keep it.
- If a fix needs a fact the text doesn't give, leave the sentence and flag it.
- Check later edits against the patterns. An edit to cleaned-up prose brings
  patterns back, and using the old text as the baseline misses them.
- New text has to match its neighbours. A table cell twice as long as the
  others, a bullet three times the length of its siblings, a colon gloss in one
  cell, or an undefined shorthand reads as added later.
- Before changing a heading, find the template the text came from, such as the
  repo's PR template or an RFC template, and compare. A heading that comes from
  the template stays unchanged, as in "Risk and how to revert" in a PR
  description or "Why this matters to the customer" in an RFC.
- A renamed heading breaks every link to it. Grep for `#Heading` anchors and
  `[[Note#Heading]]` links first, and keep a heading that other files link to.
- A PR description gives each independent change its own bullet and describes
  dependent changes in a paragraph, as `github:write-pr-description` writes
  it. Keep those bullets, and convert only a list that splits one line of
  reasoning.
- A PR body keeps each paragraph and list item on a single line. Do not wrap it
  to the repo's Markdown line length.
- Fixing a commit subject rewrites history. Propose the new subjects and wait
  for approval before rebasing or force-pushing.
- Code comments follow their language's doc conventions first, such as a Go
  doc comment starting with the name. Trimming comments belongs to
  `review:reduce-comments`.
- Write the report as prose too, in plain sentences without bold-label
  bullets.
<!-- vale Plain.VerbNo = YES -->
<!-- vale Plain.NotClause = YES -->
<!-- vale Plain.Semicolon = YES -->
