package syntax

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Scan splits source into tokens, of which the last is an EOF. It skips what it can't read, so the tokens are
// usable even if there is an error. The error joins an *Error for each mistake.
func Scan(source string) ([]Token, error) {
	s := scanner{source: source, line: 1}
	s.scanTokens()
	return s.tokens, errors.Join(s.errs...)
}

// IsUnfinished reports whether source opens more parentheses and braces than it closes.
func IsUnfinished(source string) bool {
	s := scanner{source: source, line: 1}
	s.scanTokens()
	open := 0
	for _, token := range s.tokens {
		switch token.Kind {
		case LeftParen, LeftBrace:
			open++
		case RightParen, RightBrace:
			open--
		}
	}
	return open > 0
}

type scanner struct {
	source string
	// start is where the current token starts, and current is the next byte to read.
	start, current int
	line           int
	tokens         []Token
	errs           []error
}

func (s *scanner) scanTokens() {
	for s.current < len(s.source) {
		s.start = s.current
		s.scanToken()
	}
	s.tokens = append(s.tokens, Token{Kind: EOF, Line: s.line})
}

func (s *scanner) scanToken() {
	c := s.source[s.current]
	s.current++
	switch c {
	case ' ', '\t', '\r':
	case '\n':
		s.line++
	case '(':
		s.addToken(LeftParen)
	case ')':
		s.addToken(RightParen)
	case '{':
		s.addToken(LeftBrace)
	case '}':
		s.addToken(RightBrace)
	case ',':
		s.addToken(Comma)
	case '.':
		s.addToken(Dot)
	case '-':
		s.addToken(Minus)
	case '+':
		s.addToken(Plus)
	case ';':
		s.addToken(Semicolon)
	case '*':
		s.addToken(Star)
	case '!':
		s.addOperator(Bang, BangEqual)
	case '=':
		s.addOperator(Equal, EqualEqual)
	case '<':
		s.addOperator(Less, LessEqual)
	case '>':
		s.addOperator(Greater, GreaterEqual)
	case '/':
		if s.match('/') {
			s.skipWhile(func(c byte) bool { return c != '\n' })
		} else {
			s.addToken(Slash)
		}
	case '"':
		s.scanString()
	default:
		switch {
		case isDigit(c):
			s.scanNumber()
		case isLetter(c):
			s.scanWord()
		default:
			_, size := utf8.DecodeRuneInString(s.source[s.start:])
			s.current = s.start + size
			s.addError("Unexpected character.")
		}
	}
}

func (s *scanner) scanString() {
	s.skipWhile(func(c byte) bool { return c != '"' })
	s.line += strings.Count(s.lexeme(), "\n")
	if !s.match('"') {
		s.addError("Unterminated string.")
		return
	}
	lexeme := s.lexeme()
	s.addLiteral(String, lexeme[1:len(lexeme)-1])
}

func (s *scanner) scanNumber() {
	s.skipWhile(isDigit)
	if rest := s.source[s.current:]; len(rest) >= 2 && rest[0] == '.' && isDigit(rest[1]) {
		s.current++
		s.skipWhile(isDigit)
	}
	value, err := strconv.ParseFloat(s.lexeme(), 64)
	if err != nil {
		// Digits are always a valid number, so the only possible error is that it's out of range.
		s.addError("Number too large.")
		return
	}
	s.addLiteral(Number, value)
}

func (s *scanner) scanWord() {
	s.skipWhile(func(c byte) bool { return isLetter(c) || isDigit(c) })
	if keyword, ok := keywords[s.lexeme()]; ok {
		s.addToken(keyword)
		return
	}
	s.addToken(Identifier)
}

// addOperator adds a token of kind withEqual if an equal sign follows, and of kind alone otherwise.
func (s *scanner) addOperator(alone, withEqual Kind) {
	if s.match('=') {
		s.addToken(withEqual)
		return
	}
	s.addToken(alone)
}

func (s *scanner) addToken(kind Kind) {
	s.addLiteral(kind, nil)
}

func (s *scanner) addLiteral(kind Kind, value any) {
	s.tokens = append(s.tokens, Token{Kind: kind, Lexeme: s.lexeme(), Literal: value, Line: s.line})
}

func (s *scanner) addError(message string) {
	s.errs = append(s.errs, &Error{Line: s.line, Message: message})
}

// lexeme returns the part of the current token that was read so far.
func (s *scanner) lexeme() string {
	return s.source[s.start:s.current]
}

// match reads the next byte if it is want, and reports whether it did.
func (s *scanner) match(want byte) bool {
	if s.current == len(s.source) || s.source[s.current] != want {
		return false
	}
	s.current++
	return true
}

func (s *scanner) skipWhile(accept func(c byte) bool) {
	for s.current < len(s.source) && accept(s.source[s.current]) {
		s.current++
	}
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func isLetter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_'
}
