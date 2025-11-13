package __obf_5c48c36c492a1059

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	TokenKindEOF          TokenKind = "<eof>"
	TokenKindIdent        TokenKind = "<ident>"
	TokenKindKeyword      TokenKind = "<keyword>"
	TokenKindInt          TokenKind = "<int>"
	TokenKindFloat        TokenKind = "<float>"
	TokenKindString       TokenKind = "<string>"
	TokenKindDot                    = "."
	TokenKindSingleEQ     TokenKind = "="
	TokenKindDoubleEQ     TokenKind = "=="
	TokenKindNE           TokenKind = "!="
	TokenKindLT           TokenKind = "<"
	TokenKindLE           TokenKind = "<="
	TokenKindGT           TokenKind = ">"
	TokenKindGE           TokenKind = ">="
	TokenKindQuestionMark TokenKind = "?"

	TokenKindPlus  TokenKind = "+"
	TokenKindMinus TokenKind = "-"
	TokenKindMul   TokenKind = "*"
	TokenKindDiv   TokenKind = "/"
	TokenKindMod   TokenKind = "%"

	TokenKindArrow TokenKind = "->"
	TokenKindDash  TokenKind = "::"

	TokenKindLParen   TokenKind = "("
	TokenKindRParen   TokenKind = ")"
	TokenKindLBrace   TokenKind = "{"
	TokenKindRBrace   TokenKind = "}"
	TokenKindLBracket TokenKind = "["
	TokenKindRBracket TokenKind = "]"

	TokenKindComma     TokenKind = ","
	TokenKindColon     TokenKind = ":"
	TokenKindAtSign    TokenKind = "@"
	TokenKindSemicolon TokenKind = ";"
)

const (
	Unquoted = iota + 1
	DoubleQuote
	BackTicks
)

type Pos int
type TokenKind string

type Token struct {
	Pos Pos
	End Pos

	Kind      TokenKind
	String    string
	Base      int // 10 or 16 on TokenKindInt
	QuoteType int
}

func (__obf_53d0a43f0057ca12 *Token) ToString() string {
	if __obf_53d0a43f0057ca12.Kind == TokenKindKeyword {
		return strings.ToUpper(__obf_53d0a43f0057ca12.String)
	}
	return __obf_53d0a43f0057ca12.String
}

type __obf_7e61d5baae310ade struct {
	__obf_ed55b9054b309547 int
	__obf_8374da3dda57f147 *Token
}

type Lexer struct {
	__obf_7e61d5baae310ade

	__obf_b4b276d1aca49bfe string
}

func NewLexer(__obf_c8badf87dbef097b string) *Lexer {
	return &Lexer{__obf_b4b276d1aca49bfe: __obf_c8badf87dbef097b}
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_4cd08821d57c8bca() __obf_7e61d5baae310ade {
	return __obf_1d199ad45daf2826.__obf_7e61d5baae310ade
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_47c426afe6662a10(__obf_87553397f05a07a3 __obf_7e61d5baae310ade) {
	__obf_1d199ad45daf2826.__obf_7e61d5baae310ade = __obf_87553397f05a07a3
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_95b11ab54920ea56(__obf_ba4ac89e1e016a6c int) {
	__obf_1d199ad45daf2826.__obf_ed55b9054b309547 += __obf_ba4ac89e1e016a6c
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_14a92bde3b5b849b(__obf_24e20f5c1f551690, __obf_43c5af23a40588a8 int) string {
	return __obf_1d199ad45daf2826.__obf_b4b276d1aca49bfe[__obf_1d199ad45daf2826.__obf_ed55b9054b309547+__obf_24e20f5c1f551690 : __obf_1d199ad45daf2826.__obf_ed55b9054b309547+__obf_43c5af23a40588a8]
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_990f753dedca3004(__obf_ba4ac89e1e016a6c int) byte {
	return __obf_1d199ad45daf2826.__obf_b4b276d1aca49bfe[__obf_1d199ad45daf2826.__obf_ed55b9054b309547+__obf_ba4ac89e1e016a6c]
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_3b03925b3bff35f9(__obf_ba4ac89e1e016a6c int) bool {
	return __obf_1d199ad45daf2826.__obf_ed55b9054b309547+__obf_ba4ac89e1e016a6c < len(__obf_1d199ad45daf2826.__obf_b4b276d1aca49bfe)
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_609003cd9dfb02d0(__obf_db617a8291b612d1 string) bool {
	return __obf_3b8c788c1048ef02.Contains(__obf_db617a8291b612d1)
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_a44886981cab0117() error {
	__obf_24e20f5c1f551690 := 0
	__obf_398350eb3c4ca8ad := 10
	if __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '+' || __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '-' {
		// skip sign
		__obf_24e20f5c1f551690++
	}
	if __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '0' && __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == 'x' {
		__obf_24e20f5c1f551690 += 2
		__obf_398350eb3c4ca8ad = 16
	}

	__obf_87f39cb247949d14 := false
	__obf_2564cff4ce2a169e := TokenKindInt
	__obf_18ed9bb43cc64e92 := false
	for __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) {
		__obf_18ed9bb43cc64e92 = true
		__obf_aa8130793a1a40bc := __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690)
		switch {
		case __obf_398350eb3c4ca8ad == 10 && IsDigit(__obf_aa8130793a1a40bc):
			__obf_24e20f5c1f551690++
			continue
		case __obf_398350eb3c4ca8ad == 16 && IsHexDigit(__obf_aa8130793a1a40bc):
			__obf_24e20f5c1f551690++
			continue
		case __obf_aa8130793a1a40bc == '.': // float
			__obf_2564cff4ce2a169e = TokenKindFloat
			__obf_24e20f5c1f551690++
			continue
		case __obf_398350eb3c4ca8ad != 16 && (__obf_aa8130793a1a40bc == 'e' || __obf_aa8130793a1a40bc == 'E' || __obf_aa8130793a1a40bc == 'p' || __obf_aa8130793a1a40bc == 'P'):
			if __obf_87f39cb247949d14 {
				return errors.New("invalid number")
			}
			__obf_24e20f5c1f551690++
			if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && (__obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) == '+' || __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) == '-') {
				__obf_24e20f5c1f551690++
			}
			if !__obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) || !IsDigit(__obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690)) {
				return errors.New("exponent part should contain at least one digit")
			}
			__obf_87f39cb247949d14 = true
			continue
		}
		break
	}
	if (__obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && IsIdentPart(__obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690))) || !__obf_18ed9bb43cc64e92 {
		return errors.New("invalid number")
	}
	__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = &Token{
		Kind:   __obf_2564cff4ce2a169e,
		String: __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, __obf_24e20f5c1f551690),
		Pos:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547),
		End:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + __obf_24e20f5c1f551690),
		Base:   __obf_398350eb3c4ca8ad,
	}
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(__obf_24e20f5c1f551690)
	return nil
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_8b8ac9fb1aca55c2(_ Pos) error {
	__obf_b3c45e8c9bf6beeb := &Token{}
	__obf_076c610856f8e7cb := Unquoted
	if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(0) && (__obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '`' || __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '"') {
		if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(0) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '`' {
			__obf_076c610856f8e7cb = BackTicks
		} else {
			__obf_076c610856f8e7cb = DoubleQuote
		}
		__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(1)
	}

	__obf_24e20f5c1f551690 := 0
	if __obf_076c610856f8e7cb == Unquoted {
		if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) == '$' {
			__obf_24e20f5c1f551690++
		}
		for __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && IsIdentPart(__obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690)) {
			__obf_24e20f5c1f551690++
		}
	} else {
		for __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && (__obf_076c610856f8e7cb == BackTicks && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != '`' ||
			__obf_076c610856f8e7cb == DoubleQuote && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != '"') {
			__obf_24e20f5c1f551690++
		}
		if !__obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) || (__obf_076c610856f8e7cb == BackTicks && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != '`') ||
			(__obf_076c610856f8e7cb == DoubleQuote && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != '"') {
			return fmt.Errorf("unclosed quoted identifier: %s", __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, __obf_24e20f5c1f551690))
		}
	}
	__obf_14a92bde3b5b849b := __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, __obf_24e20f5c1f551690)
	if __obf_076c610856f8e7cb == Unquoted && __obf_1d199ad45daf2826.__obf_609003cd9dfb02d0(strings.ToUpper(__obf_14a92bde3b5b849b)) {
		__obf_b3c45e8c9bf6beeb.Kind = TokenKindKeyword
	} else {
		__obf_b3c45e8c9bf6beeb.Kind = TokenKindIdent
	}
	__obf_b3c45e8c9bf6beeb.Pos = Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547)
	__obf_b3c45e8c9bf6beeb.End = Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + __obf_24e20f5c1f551690)
	__obf_b3c45e8c9bf6beeb.String = __obf_14a92bde3b5b849b
	__obf_b3c45e8c9bf6beeb.QuoteType = __obf_076c610856f8e7cb
	__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = __obf_b3c45e8c9bf6beeb

	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(__obf_24e20f5c1f551690)
	if __obf_076c610856f8e7cb != Unquoted {
		__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(1)
	}
	return nil
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_8ddd284c29d558fb() {
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(2)
	__obf_24e20f5c1f551690 := 0
	for __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != '\r' && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != '\n' {
		__obf_24e20f5c1f551690++
	}
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(__obf_24e20f5c1f551690 + 1)
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_c6afe8e22b4160ad() {
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(2)
	__obf_24e20f5c1f551690 := 0
	for !__obf_1d199ad45daf2826.__obf_c2376e843bddd871() {
		if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690+1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) == '*' && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690+1) == '/' {
			__obf_24e20f5c1f551690 += 2
			break
		}
		__obf_24e20f5c1f551690++
	}
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(__obf_24e20f5c1f551690)
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_f8ee3910f2992b19() error {
	__obf_24e20f5c1f551690 := 1
	__obf_a3e6df3be98a7426 := byte('\'')
	for __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(__obf_24e20f5c1f551690) != __obf_a3e6df3be98a7426 {
		__obf_24e20f5c1f551690++
	}
	if !__obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(__obf_24e20f5c1f551690) {
		return errors.New("invalid string")
	}
	__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = &Token{
		Kind:   TokenKindString,
		String: __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(1, __obf_24e20f5c1f551690),
		Pos:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + 1),
		End:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + __obf_24e20f5c1f551690),
	}
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(__obf_24e20f5c1f551690 + 1)
	return nil
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_2e09a2f90e487f94() {
	for !__obf_1d199ad45daf2826.__obf_c2376e843bddd871() {
		__obf_1d199ad45daf2826.__obf_f71ff626f26d2fb4()
		if !__obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(0) {
			return
		}
		switch __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) {
		case '-':
			if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '-' {
				__obf_1d199ad45daf2826.__obf_8ddd284c29d558fb()
				continue
			}
			return
		case '/': // multi-line comment
			if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '*' {
				__obf_1d199ad45daf2826.__obf_c6afe8e22b4160ad()
				continue
			}
			return
		case '\r', '\n':
			// skip \r\n or \n\r
			__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(1)
		default:
			return
		}
	}
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_5dd737481f2df8a6() (*Token, error) {
	__obf_00e472233db7ed1f := __obf_1d199ad45daf2826.__obf_4cd08821d57c8bca()
	if __obf_f9df8023208e8f14 := __obf_1d199ad45daf2826.__obf_96ef9a92c329743d(); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_b3c45e8c9bf6beeb := __obf_1d199ad45daf2826.__obf_8374da3dda57f147

	__obf_1d199ad45daf2826.__obf_47c426afe6662a10(__obf_00e472233db7ed1f)
	return __obf_b3c45e8c9bf6beeb, nil
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_f65389c0726d8708(__obf_558426060b1e63dd *Token) bool {
	return __obf_558426060b1e63dd != nil && (__obf_558426060b1e63dd.Kind == TokenKindIdent ||
		__obf_558426060b1e63dd.Kind == TokenKindKeyword ||
		__obf_558426060b1e63dd.Kind == TokenKindInt ||
		__obf_558426060b1e63dd.Kind == TokenKindFloat ||
		__obf_558426060b1e63dd.Kind == TokenKindString)
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_96ef9a92c329743d() error {
	// clear last token
	__obf_8374da3dda57f147 := __obf_1d199ad45daf2826.__obf_8374da3dda57f147
	__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = nil
	__obf_1d199ad45daf2826.__obf_2e09a2f90e487f94()
	__obf_1d199ad45daf2826.__obf_f71ff626f26d2fb4()
	if __obf_1d199ad45daf2826.__obf_c2376e843bddd871() {
		return nil
	}
	switch __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) {
	case '>', '<', '!', '=', '|':
		if __obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '|' && __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '|' || // ||
			__obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '<' && __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '>' || // <>
			__obf_1d199ad45daf2826.__obf_990f753dedca3004(0) == '=' && __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '=' || // ==
			__obf_1d199ad45daf2826.__obf_990f753dedca3004(0) != '|' && __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '=' { // |=
			__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = &Token{
				String: __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, 2),
				Kind:   TokenKind(__obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, 2)),
				Pos:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547),
				End:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + 2),
			}
			__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(2)
			return nil
		}

	case '+', '-':
		// hasPrecedenceToken is used to distinguish between unary and binary operators
		if !__obf_1d199ad45daf2826.__obf_f65389c0726d8708(__obf_8374da3dda57f147) && __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && IsDigit(__obf_1d199ad45daf2826.__obf_990f753dedca3004(1)) {
			return __obf_1d199ad45daf2826.__obf_a44886981cab0117()
		} else if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == '>' {
			__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = &Token{
				String: __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, 2),
				Kind:   TokenKindArrow,
				Pos:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547),
				End:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + 2),
			}
			__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(2)
			return nil
		}
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return __obf_1d199ad45daf2826.__obf_a44886981cab0117()
	case '`', '$', '"':
		return __obf_1d199ad45daf2826.__obf_8b8ac9fb1aca55c2(Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547))
	case '\'':
		return __obf_1d199ad45daf2826.__obf_f8ee3910f2992b19()
	case ':':
		if __obf_1d199ad45daf2826.__obf_3b03925b3bff35f9(1) && __obf_1d199ad45daf2826.__obf_990f753dedca3004(1) == ':' {
			__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = &Token{
				String: __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, 2),
				Kind:   TokenKindDash,
				Pos:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547),
				End:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + 2),
			}
			__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(2)
			return nil
		}
	case '.':
		__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = &Token{
			String: __obf_1d199ad45daf2826.__obf_14a92bde3b5b849b(0, 1),
			Kind:   TokenKindDot,
			Pos:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547),
			End:    Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + 1),
		}
		__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(1)
		return nil
	}

	if IsIdentStart(__obf_1d199ad45daf2826.__obf_990f753dedca3004(0)) {
		return __obf_1d199ad45daf2826.__obf_8b8ac9fb1aca55c2(Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547))
	}

	__obf_b3c45e8c9bf6beeb := &Token{}
	__obf_b3c45e8c9bf6beeb.Pos = Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547)
	__obf_b3c45e8c9bf6beeb.End = Pos(__obf_1d199ad45daf2826.__obf_ed55b9054b309547 + 1)
	__obf_b3c45e8c9bf6beeb.String = __obf_1d199ad45daf2826.__obf_b4b276d1aca49bfe[__obf_1d199ad45daf2826.__obf_ed55b9054b309547 : __obf_1d199ad45daf2826.__obf_ed55b9054b309547+1]
	__obf_b3c45e8c9bf6beeb.Kind = TokenKind(__obf_b3c45e8c9bf6beeb.String)
	__obf_1d199ad45daf2826.__obf_95b11ab54920ea56(1)
	__obf_1d199ad45daf2826.__obf_8374da3dda57f147 = __obf_b3c45e8c9bf6beeb
	return nil
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_c2376e843bddd871() bool {
	return __obf_1d199ad45daf2826.__obf_ed55b9054b309547 >= len(__obf_1d199ad45daf2826.__obf_b4b276d1aca49bfe)
}

func (__obf_1d199ad45daf2826 *Lexer) __obf_f71ff626f26d2fb4() {
	for !__obf_1d199ad45daf2826.__obf_c2376e843bddd871() {
		__obf_43388c257a6fdab3, __obf_e83989e56dfe4e56 := utf8.DecodeRuneInString(__obf_1d199ad45daf2826.__obf_b4b276d1aca49bfe[__obf_1d199ad45daf2826.__obf_ed55b9054b309547:])
		if !unicode.IsSpace(__obf_43388c257a6fdab3) {
			break
		}
		__obf_1d199ad45daf2826.__obf_ed55b9054b309547 += __obf_e83989e56dfe4e56
	}
}
