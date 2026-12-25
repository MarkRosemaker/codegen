# Roadmap

Work not yet done in this module.

- **`write` in the generators.** openapi-codegen and asyncapi-codegen still
  write every file on every run, changed or not. Taking `write` leaves the
  unchanged ones alone.
- **`source` in asyncapi-codegen.** It still finds its imports with goimports,
  which looks at what is installed. A table of the packages its templates use,
  as openapi-codegen has, makes the same file everywhere.
- **What `write` leaves out until a generator needs it:** YAML output, a
  file's permissions and its modification time.
