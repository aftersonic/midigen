# Examples

These files are **public demos** for the open-source repo. They use generic material only.

| File | Purpose |
|------|---------|
| `demo.json` | Starter composition you can copy or edit |
| `demo.mid` | Output of `demo.json` for quick import checks |

Regenerate the MIDI after changing `demo.json`:

```bash
go run . -input examples/demo.json -output examples/demo.mid
```

For your own music, use the [`work/`](../work/) folder instead. Those files are not committed.