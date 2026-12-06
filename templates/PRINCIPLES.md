---
name: desk-principles
description: Use when planning, prioritizing, deciding, or committing work in a desk.
---

# Principles

The desk's `README.md` records this project's conventions. Where it disagrees with these principles, the README wins.

1. **Plain files, plain Git, the smallest structure that works.** A person can read the desk without the tool. Add a folder, field, or template only once its absence has hurt.
2. **Name each thing once; keep each fact in one place.** The glossary owns the words, and each fact has one file that owns it. Other files link to it instead of copying it.
3. **Say where an item stands at the top.** The first lines give its state and what it is waiting on.
4. **Write down why.** An item states the outcome and the reason for it. The plan is written at pickup, against the code as it is then.
5. **Ask, don't guess.** Write each unknown as a question ending in `?`, in the item it blocks.
6. **Research, then decide, then build.** Research cites its sources and ends in options. A decision records the alternatives it rejected.
7. **Done is something you can watch.** Acceptance is a short list of observable checks or a numbered demo, not a list of tasks.
8. **Small, and one at a time.** A story fits in one session, and a commit holds one change of mind. Finish before starting, and take next whatever unblocks the most. New scope becomes a new item.
9. **Append, never rewrite.** A new decision supersedes an old one instead of editing it. Finished and dropped items are kept, not deleted.
10. **Agents propose; the owner decides.** An agent can draft items, options, and decisions, but a person accepts them before they bind anyone.
11. **Code never points at the desk.** The repository works without `_desk/`. What binds the team is promoted into the repository, and the desk links to it there.
