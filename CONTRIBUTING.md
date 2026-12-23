# Contribute to Lox interpreter

Bug reports, suggestions, and pull requests are welcome. Before you start a
large change, [open an issue][issues] to discuss it.

## Set up the project

1.  Install the following tools:

    *   [Go](https://go.dev/doc/install), at the version in [`go.mod`](go.mod)
        or later.
    *   [golangci-lint][golangci-lint], at the version in
        [`ci.yml`](.github/workflows/ci.yml).
    *   `make`. On Linux, also install a C compiler, which the race detector in
        `make test` needs.

1.  Clone the repository:

    ```sh
    git clone https://github.com/thirathawat/lox-interpreter.git
    cd lox-interpreter
    ```

## Code layout

A program goes through the first three `internal` packages in the order of the
following table:

| Package | Responsibility |
| --- | --- |
| `internal/syntax` | Splits source code into tokens, and parses them into a syntax tree |
| `internal/resolver` | Finds the declaration of each variable, and gives each local variable a slot |
| `internal/interp` | Runs the syntax tree |
| `internal/prompt` | Reads programs from a person, line by line |
| `main` | Reads the arguments and connects the packages |

## Make a change

The language stays the same as in the original interpreters. Suggest additions to
it in an issue first.

1.  Add a test that fails without your change. Don't change the files in
    [`testdata/craftinginterpreters`](testdata/craftinginterpreters/README.md),
    which are copies.
1.  Make the change. Use only the standard library.
1.  If the behavior or an option changes, update the [README](README.md).
1.  Run the same checks as CI:

    ```sh
    make test
    make lint
    make vuln
    ```

1.  Open a pull request that explains what changes and why.

[golangci-lint]: https://golangci-lint.run/docs/welcome/install/
[issues]: https://github.com/thirathawat/lox-interpreter/issues
