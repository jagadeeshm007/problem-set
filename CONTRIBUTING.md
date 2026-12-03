# Contributing

Thanks for helping make this a better place to learn. Every problem here is meant to be **solved by the learner**, so
contributions improve the *problems*, not the solutions.

## Ways to help
- **Fix a wrong or flaky test.** Open a "Test bug" issue with the command, the output, and why you think the test is wrong.
- **Improve a spec.** Clearer question.md wording, better hints, more interview questions, corrected facts.
- **Add a problem** to any track (see each track's `CLAUDE.md` → "Candidate new problems" for ideas).
- **Add a review/debug drill** to `judgment/` or a design prompt to `system-design/`.
- **Share how you used it.** Discussions are open for study groups, progress posts and questions.

## Writing or improving handbook pages and stories
Pages live in `website/src/content/docs/handbook/<section>/` and `website/src/content/docs/stories/<category>/`.
Keep the page template (TL;DR → concepts → trade-offs → when to use → case study → interview questions → practice in
this repo → sources) and set `lastReviewed` in the frontmatter when you check facts. **Cite primary sources** (papers,
official docs, company postmortems), and leave out anything you can't verify. Diagrams: use ```` ```mermaid ```` code blocks (flowcharts, sequence, state, git graphs). They render in the browser and
follow the light/dark theme. Avoid `;` inside sequence-diagram messages (Mermaid treats it as a statement break).
Preview with `make docs-dev`; `make docs` must pass the link checker.

## Rules for new or changed problems
1. Keep the layout: `problem_N/question.md` (Why it matters · What you implement · Concepts · Hints in `<details>` ·
   Interview drill · Stretch), `problem_N/README.md`, `problem_N/src/` (starter code), tests in `src/*_test.go` (Go) or
   `problem_N/tests/` (other tracks).
2. **Starter code compiles and the tests fail on it.** Every test must pass on a correct solution and must never hang
   (use timeouts / `testing/synctest`).
3. **Never commit solutions.** Verify your tests against your own solution locally, then keep it out of the PR.
4. Tests need no network and no API keys (fake LLMs, local servers, containers that skip when Docker is missing).
5. Don't change existing tests in a way that breaks people's solved work. Add a new `levelK_test` file instead.
6. Run the track's tests and formatters (`make test-all`, `gofmt`, `ruff`) before opening the PR.

## Development
```bash
make doctor && make setup
make test T=go P=3            # one problem
cd goLang && make test-all    # a whole track (expect failures: these are starter files)
```

## Pull requests
Small and focused, one problem or fix per PR, with a short description of what a learner gains. Maintainers review
everything; `main` is protected, so all changes land through PRs.

By contributing you agree your work is released under the [MIT License](LICENSE) and that you'll follow the
[Code of Conduct](CODE_OF_CONDUCT.md).
