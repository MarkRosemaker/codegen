---
tagline: What every Go code generator needs, written once.
---

`codegen` is a set of small Go packages for whoever writes a code generator. A generator reads its input, renders
templates, and then meets the same problems as every other: names that are no Go identifiers, imports that depend on what
the templates used, descriptions that are to become doc comments, files that should only change when their content does,
and tests that compare what it wrote with what it should write.

They were written twice, in [`openapi-codegen`](https://github.com/MarkRosemaker/openapi-codegen) and
[`asyncapi-codegen`](https://github.com/MarkRosemaker/asyncapi-codegen), and had drifted apart. Both now take them from
here, all but [what is left](docs/roadmap.md). Each package can be used alone.
