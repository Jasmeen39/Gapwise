# Development workflow

1. Create a branch for one focused task, for example `feature/health-endpoint`.
2. Follow the disciplined engineering sequence detailed in [AGENTS.md](../AGENTS.md):
   - **Inspect**: Read relevant code and documentation before editing.
   - **Identify**: Pinpoint the problem and affected components.
   - **Explain**: Teach unfamiliar concepts before implementing.
   - **Plan**: Formulate a small, concrete plan.
   - **Implement**: Make focused, vertical slice changes.
   - **Verify**: Run tests, builds, and linters.
   - **Maintain**: Update documentation, schemas, and sprint tracking in the same task.
   - **Report**: Summarize changes, verification, and next steps.
3. Run relevant checks locally (`go test ./...`, `go vet ./...`, `npm run typecheck`, `npm run build`).
4. Review the diff and remove unrelated edits.
5. Commit with a clear message.
6. Push and open a pull request; CI must pass before merging.

For solo development, the pull request is still useful as a review checkpoint. Do not merge failing checks without understanding and resolving the failure.
