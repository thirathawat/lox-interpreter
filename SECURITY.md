# Security policy

## Supported versions

Security fixes apply to the latest version only.

## Report a vulnerability

Don't open a public issue for a security vulnerability. Instead, [report it
privately on GitHub][report]. In the report, include the following information:

*   The version that you use.
*   The steps to reproduce the problem, with a Lox program if one is needed.
*   What an attacker can do.

A Lox program can only print text and read the time. If you find a program that
can do anything else, such as read a file, or one that crashes the tool instead of
giving an error, report it as a vulnerability.

The tool doesn't limit how long a program runs or how much memory it uses, as
described in [Limits](README.md#limits). Reports about the lack of a limit aren't
treated as vulnerabilities.

[report]: https://github.com/thirathawat/lox-interpreter/security/advisories/new
