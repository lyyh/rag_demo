# Generate empty conversation titles from the first question

Labels: `ready-for-agent`, `bug`

## Parent

`docs/bugs/bug_20260615.md`

## What to build

Change the conversation creation flow so new conversations are not given repeated project-derived titles by the frontend. A newly created conversation should use the backend's empty-conversation placeholder for display, and once the operator sends the first question, the conversation title should be updated to a deterministic summary of that question.

The first version should not call the LLM for title generation. Use a deterministic cleanup and truncation rule so title generation adds no external model dependency, latency, or cost. Once the question is sent, the workspace should refresh the conversation list so the operator sees the new title and the updated ordering.

## Acceptance criteria

- [ ] Creating multiple conversations in the same project no longer stores repeated project-derived titles from the frontend.
- [ ] A newly created empty conversation displays the backend placeholder title until the operator asks the first question.
- [ ] Sending the first operator question updates the conversation title to a cleaned, truncated summary of that question.
- [ ] Sending later messages does not overwrite a conversation title that has already moved past the placeholder.
- [ ] After a successful question response, the workspace refreshes the conversation list without losing the selected conversation.
- [ ] Backend tests cover placeholder creation, first-question title update, non-placeholder preservation, whitespace cleanup, and long-question truncation.
- [ ] Existing backend and frontend checks relevant to this flow pass.

## Blocked by

None - can start immediately.
