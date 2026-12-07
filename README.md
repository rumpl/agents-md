# agents-md

A linter for the Markdown files agents read and write: `AGENTS.md`, skills and reference docs.

```sh
go install github.com/rumpl/agents-md@latest
agents-md [-config file] [root]
agents-md -list-rules
```

## Rules

| Rule | Fails on |
|---|---|
| `links` | a relative link whose file, or heading anchor (GitHub slugs, numbered repeats, `<a name>`/`<a id>`), does not exist |
| `no-history` | change-history annotations: which pull request added a line, progress markers, decision dates; version control holds history |
| `no-line-references` | `file.go:42` citations of files in the tree, which go stale with the next edit; name the file and the symbol |
| `skills` | a skill directory without a `SKILL.md` or a plugin marker, a `name` other than its directory, or a missing or overlong `description` |
| `skills-index` | a skill the index document does not list by the path of its `SKILL.md` |

No rule reads text inside fenced code blocks.

## Configuration

The linter reads `.agents-md.yaml` at the root, or the file `-config` names. Without one, every rule runs with its defaults. Unknown keys and unknown rule names are errors.

```yaml
# Paths no rule reads, in .dockerignore syntax. Setting this replaces the default; .git is always skipped.
ignore: ["**/node_modules", "**/testdata", "**/vendor"]

rules:
  # Every rule accepts:
  #   enabled: false     turn the rule off
  #   exclude: [...]     paths the rule does not check, in .dockerignore syntax

  links:
    allow_missing: []               # targets accepted even though they don't exist
    allow_missing_from: ""          # an ignore file whose patterns join allow_missing, e.g. .dockerignore
                                    # when the linter runs in a build context that leaves those paths out

  no-history:
    exclude: ["docs/design/**"]     # documents that record past decisions
    patterns: [...]                 # regular expressions; replaces the defaults

  no-line-references:
    extensions: [go, yaml, yml, md, sh, ts, proto, json, tf]

  skills:
    dir: .agents/skills
    max_description: 1024
    plugin_markers: [.claude-plugin]

  skills-index:
    dir: .agents/skills
    index: AGENTS.md                # must contain each skill's "<dir>/<name>/SKILL.md"
```

An excluded document is still a valid link target: `links` resolves anchors in it, it just doesn't check the links it contains.

## License

[MIT](LICENSE)
