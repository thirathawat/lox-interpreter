# Test suite of the original Lox interpreters

The `.lox` files in this directory are unmodified copies from the `test`
directory of [`munificent/craftinginterpreters`][source], at commit
`a0b077c8e8a73fa9c9ce80d4b31c21dc07af1d6b`. They're available under the
[MIT License](LICENSE).

`TestSuite` runs each program and compares the result with the comments in it.

The following files aren't copied, because they don't apply to this project:

| Files | Reason |
| --- | --- |
| `benchmark/*` | They measure speed, and the original test runner skips them too. |
| `scanning/*`, `expressions/*` | They test the output of unfinished interpreters from early chapters of the book. |
| `limit/loop_too_large.lox`, `limit/no_reuse_constants.lox`, `limit/too_many_constants.lox`, `limit/too_many_locals.lox`, `limit/too_many_upvalues.lox` | They test limits of the bytecode in the C interpreter. The original Java interpreter doesn't have the limits either. |

[source]: https://github.com/munificent/craftinginterpreters/tree/a0b077c8e8a73fa9c9ce80d4b31c21dc07af1d6b/test
