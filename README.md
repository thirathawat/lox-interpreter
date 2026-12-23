# Lox interpreter

[![CI][ci-badge]][ci]
[![License: MIT][license-badge]](LICENSE)

`lox-interpreter` is a command-line tool that runs programs written in
[Lox][lox], the scripting language from the book
[*Crafting Interpreters*][book] by Robert Nystrom. It's written in Go and uses
only the standard library.

## Before you begin

Lox interpreter runs on macOS and Linux. To install it, you need
[Go](https://go.dev/doc/install) 1.27.5 or later.

## Get started

To install the tool and run an example, do the following:

1.  Install the command:

    ```sh
    go install github.com/thirathawat/lox-interpreter@latest
    ```

    Go installs it in `$(go env GOPATH)/bin` unless you set `GOBIN`. Make sure
    that the directory is in your `PATH`.

1.  Save the following program as `shapes.lox`:

    ```none
    class Shape {
      init(name) { this.name = name; }
      describe() { print this.name + " with area:"; print this.area(); }
    }

    class Square < Shape {
      init(side) {
        super.init("Square");
        this.side = side;
      }
      area() { return this.side * this.side; }
    }

    for (var side = 1; side <= 2; side = side + 1) {
      Square(side).describe();
    }
    ```

1.  Run the program:

    ```sh
    lox-interpreter shapes.lox
    ```

    The output is the following:

    ```none
    Square with area:
    1
    Square with area:
    4
    ```

## Run a program

The following table shows the ways to run a program. Replace `FILE` with the path
of a file that contains the program:

| Command | What it runs |
| --- | --- |
| `lox-interpreter FILE` | The program in the file |
| `lox-interpreter < FILE` | The program from the standard input |
| `lox-interpreter` | The statements that you enter at a prompt |

To print a summary of the options, run `lox-interpreter -h`.

### Use the prompt

At the `>` prompt, enter a statement. Variables, functions, and classes stay
available until you leave, even after an error. If a parenthesis or a brace is
still open at the end of the line, the prompt changes to `...`, and you can
continue on the next line:

```none
> fun double(n) {
...   return n * 2;
... }
> print double(21);
42
```

To leave the prompt, press Control+D. To stop a program that doesn't end, press
Control+C, which also ends the session.

## Language

For a full description, see [The Lox Language][lox]. The following table is a
summary:

| Feature | Example |
| --- | --- |
| Values | `nil`, `true`, `12.5`, `"text"` |
| Arithmetic | `(a + b) * -c / 2`. The `+` operator also joins two strings. |
| Comparison | `a < b`, `a >= b`, `a == b`, `a != b` |
| Logic | `!a`, `a and b`, `a or b`. Only `false` and `nil` count as false. |
| Variables | `var a = 1;`, `a = 2;` |
| Output | `print a;` |
| Control flow | `if (a) b(); else c();`, `while (a) b();`, `for (var i = 0; i < 3; i = i + 1) print i;` |
| Functions | `fun add(a, b) { return a + b; }` |
| Classes | `class B < A { init(x) { super.init(x); this.y = x; } }` |
| Time in seconds since 1970 | `clock()` |
| Comments | `// text` |

## Errors

The tool prints errors to the standard error stream. An error in a program
includes the line number. The following table describes the exit statuses, which
are those of the original Lox interpreters:

| Status | Meaning |
| --- | --- |
| `0` | The program ended without an error. |
| `64` | The arguments of the command are wrong. |
| `65` | The source code has a mistake. The program didn't start. |
| `70` | The program made a mistake while it ran, such as calling a number. |
| `74` | The tool can't read the program, or can't write its output. |

At the prompt, mistakes in the programs that you enter don't change the exit
status.

## Limits

The tool reports an error if a program exceeds one of the following limits:

*   Statements can be inside each other up to 1,000 levels deep.
*   A statement can have up to about 10,000 words and symbols, not counting the
    statements inside it.
*   A function can have up to 255 parameters, and a call up to 255 arguments.
*   Functions can call each other to a depth that depends on how complex they are.
    A simple recursive function can go more than 25,000 calls deep. After that,
    the error is `Stack overflow.`

The tool doesn't limit how long a program runs or how much memory its data uses.

## Differences from the original interpreters

The book has one interpreter in Java and one in C. This project passes
[their tests](testdata/craftinginterpreters/README.md), apart from those that
don't apply to it. Where the two interpreters differ, it usually follows the one in
Java. The following differences are intentional:

*   Numbers never print with an exponent, so `10000000 * 10` prints `100000000`.
*   Division of zero by zero gives a value that isn't equal to itself, as in the C
    interpreter.
*   A number in the source code that's too large to represent is an error.
*   If there are several mistakes at the same word or symbol, the tool reports only
    the first. For example, several blocks without an end give one error.
*   If the source code has several mistakes, those about variables and classes
    come in the order of the lines, which the Java interpreter doesn't always do.
*   At the prompt, a statement can continue over several lines while a parenthesis
    or a brace is open.

## Contribute

To report a bug or suggest a change, [open an issue][issues]. To work on the
code, see [Contribute to Lox interpreter](CONTRIBUTING.md). To report a
vulnerability, follow the [security policy](SECURITY.md).

Lox interpreter is an independent project. It isn't affiliated with *Crafting
Interpreters* or its author.

## License

This project is available under the [MIT License](LICENSE). The files in
[`testdata/craftinginterpreters`](testdata/craftinginterpreters) are copyright
Robert Nystrom and have [their own MIT License](testdata/craftinginterpreters/LICENSE).

[book]: https://craftinginterpreters.com/
[ci]: https://github.com/thirathawat/lox-interpreter/actions/workflows/ci.yml
[ci-badge]: https://github.com/thirathawat/lox-interpreter/actions/workflows/ci.yml/badge.svg?branch=main
[issues]: https://github.com/thirathawat/lox-interpreter/issues
[license-badge]: https://img.shields.io/badge/license-MIT-blue.svg
[lox]: https://craftinginterpreters.com/the-lox-language.html
