# The four prompts you're replacing (all from real codebases, anonymised)

## 1. `code_review_system.md` (system prompt of a PR-review agent)
```
You are an AI. Review the code. IMPORTANT: be thorough!!! You MUST find ALL bugs. NEVER miss anything. ALWAYS be helpful.
```

## 2. `extract_call.md` (compliance judge for sales-call transcripts)
```
Read this call and tell me if the agent was compliant and give json. {{transcript}}
```

## 3. `long_doc_qa.md` (answering questions over 30 pages of policy documents)
```
{{question}}
Here are the docs: {{documents}}
Answer the question.
```

## 4. `CLAUDE.md` (for an orders service in Go)
```
This is a Go project. Write good code. CRITICAL: ALWAYS RUN TESTS!!! Don't break things. Use best practices.
Our DB password for local dev is hunter2.
```
