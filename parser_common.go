package __obf_5c48c36c492a1059

import (
	"errors"
	"fmt"
	"strings"
)

type Parser struct {
	__obf_2353297a02ec86f0 *Lexer
}

func NewParser(__obf_ef127c6cef1504b5 string) *Parser {
	return &Parser{
		__obf_2353297a02ec86f0: NewLexer(__obf_ef127c6cef1504b5),
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_4e57fd599e2f7f61() TokenKind {
	if __obf_6c08726dd835665f.__obf_558426060b1e63dd() == nil {
		return TokenKindEOF
	}
	return __obf_6c08726dd835665f.__obf_558426060b1e63dd().Kind
}

func (__obf_6c08726dd835665f *Parser) __obf_558426060b1e63dd() *Token {
	return __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_8374da3dda57f147
}

func (__obf_6c08726dd835665f *Parser) End() Pos {
	if __obf_6c08726dd835665f.__obf_558426060b1e63dd() == nil {
		return Pos(__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_ed55b9054b309547 + 1)
	}
	return __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
}

func (__obf_6c08726dd835665f *Parser) Start() Pos {
	__obf_558426060b1e63dd := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	if __obf_558426060b1e63dd == nil {
		return Pos(__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_ed55b9054b309547)
	}
	return __obf_558426060b1e63dd.Pos
}

func (__obf_6c08726dd835665f *Parser) __obf_cd8743658787109f(__obf_6e0d357bd2f4b91d TokenKind) bool {
	return __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61() == __obf_6e0d357bd2f4b91d ||
		(__obf_6e0d357bd2f4b91d == TokenKindIdent && __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61() == TokenKindKeyword)
}

// expectTokenKind consumes the last token if it is the given kind.
func (__obf_6c08726dd835665f *Parser) __obf_36d8de84971f286a(__obf_6e0d357bd2f4b91d TokenKind) error {
	if __obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(__obf_6e0d357bd2f4b91d); __obf_8374da3dda57f147 != nil {
		return nil
	}
	return fmt.Errorf("expected the last token kind is: %s, but got %s", __obf_6e0d357bd2f4b91d, __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
}

func (__obf_6c08726dd835665f *Parser) __obf_e84f5d6ccb7f9034(__obf_6e0d357bd2f4b91d TokenKind) *Token {
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(__obf_6e0d357bd2f4b91d) {
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return __obf_8374da3dda57f147
	}
	return nil
}

func (__obf_6c08726dd835665f *Parser) __obf_01727705d155e7f0(__obf_6faea1d9e070bb23 string) bool {
	return __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindKeyword) && strings.EqualFold(__obf_6c08726dd835665f.__obf_558426060b1e63dd().String, __obf_6faea1d9e070bb23)
}

func (__obf_6c08726dd835665f *Parser) __obf_cc15982b0e0ac834(__obf_3b8c788c1048ef02 ...string) bool {
	for _, __obf_6faea1d9e070bb23 := range __obf_3b8c788c1048ef02 {
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(__obf_6faea1d9e070bb23) {
			return true
		}
	}
	return false
}

func (__obf_6c08726dd835665f *Parser) __obf_dacc31b9f04ce5fe(__obf_6faea1d9e070bb23 string) error {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(__obf_6faea1d9e070bb23) {
		return fmt.Errorf("expected keyword: %s, but got %s", __obf_6faea1d9e070bb23, __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	return nil
}

func (__obf_6c08726dd835665f *Parser) __obf_3fe43dc28adce3b4(__obf_3b8c788c1048ef02 ...string) bool {
	__obf_00e472233db7ed1f := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_4cd08821d57c8bca()
	for _, __obf_6faea1d9e070bb23 := range __obf_3b8c788c1048ef02 {
		if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(__obf_6faea1d9e070bb23) {
			__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_47c426afe6662a10(__obf_00e472233db7ed1f)
			return false
		}
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	}
	return true
}

func (__obf_6c08726dd835665f *Parser) __obf_8f4583262da9b6cc() *Ident {
	if __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61() != TokenKindIdent {
		return nil
	}
	__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	return &Ident{
		__obf_90a4bf0f7d565865: __obf_8374da3dda57f147.Pos,
		__obf_4806eb5085216a49: __obf_8374da3dda57f147.End,
		Name:                   __obf_8374da3dda57f147.String,
		QuoteType:              __obf_8374da3dda57f147.QuoteType,
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_5625dca650d2f057() (*Ident, error) {
	__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindIdent); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_db617a8291b612d1 := &Ident{
		__obf_90a4bf0f7d565865: __obf_8374da3dda57f147.Pos,
		__obf_4806eb5085216a49: __obf_8374da3dda57f147.End,
		Name:                   __obf_8374da3dda57f147.String,
		QuoteType:              __obf_8374da3dda57f147.QuoteType,
	}
	return __obf_db617a8291b612d1, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_6e47b53bc62fe3df() (*Ident, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		return __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	case __obf_6c08726dd835665f.__obf_cd8743658787109f("*"):
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return &Ident{
			__obf_90a4bf0f7d565865: __obf_8374da3dda57f147.Pos,
			__obf_4806eb5085216a49: __obf_8374da3dda57f147.End,
			Name:                   __obf_8374da3dda57f147.String,
		}, nil
	default:
		return nil, fmt.Errorf("expected <ident> or *, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_1791852df6635ee2(_ Pos) (*Ident, error) {
	if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindDot) == nil {
		return nil, nil // nolint
	}
	return __obf_6c08726dd835665f.__obf_5625dca650d2f057()
}

func (__obf_6c08726dd835665f *Parser) __obf_9c7d861466756f00() (*UUID, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordUuid); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_8cb21bf43e9535f8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &UUID{
		Value: __obf_8cb21bf43e9535f8,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_77397b469e57a5df() (*UUID, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordUuid) {
		return nil, nil // nolint
	}
	return __obf_6c08726dd835665f.__obf_9c7d861466756f00()
}

func (__obf_6c08726dd835665f *Parser) __obf_283dcfe915ae5f8b() (*StringLiteral, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordComment) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
}

func (__obf_6c08726dd835665f *Parser) __obf_4c8ef15bbd069810() (bool, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIf) {
		return false, nil
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExists); __obf_f9df8023208e8f14 != nil {
		return false, __obf_f9df8023208e8f14
	}
	return true, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f693198e33013f39() (bool, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIf) {
		return false, nil
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordNot); __obf_f9df8023208e8f14 != nil {
		return false, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExists); __obf_f9df8023208e8f14 != nil {
		return false, __obf_f9df8023208e8f14
	}
	return true, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_b84915b7d75ca0c2(__obf_ec144168e09b07ef Pos) (*NumberLiteral, error) {
	__obf_bbf234a6ecd3f4e8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_bbf234a6ecd3f4e8.Base != 10 {
		return nil, fmt.Errorf("invalid decimal literal: %q", __obf_bbf234a6ecd3f4e8.Literal)
	}
	return __obf_bbf234a6ecd3f4e8, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_be6d7010cf6942c1(__obf_ec144168e09b07ef Pos) (*NumberLiteral, error) {
	var __obf_f9df8023208e8f14 error

	__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt):
		__obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindInt)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindFloat):
		__obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindFloat)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_8374da3dda57f147 = __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindInt); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_8374da3dda57f147.Base != 10 {
			return nil, fmt.Errorf("invalid decimal literal: %q", __obf_8374da3dda57f147.String)
		}
		__obf_8374da3dda57f147.String = "." + __obf_8374da3dda57f147.String
		__obf_8374da3dda57f147.Kind = TokenKindFloat
	default:
		return nil, fmt.Errorf("expected <int> or <float>, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bbf234a6ecd3f4e8 := &NumberLiteral{
		NumPos:  __obf_ec144168e09b07ef,
		NumEnd:  __obf_8374da3dda57f147.End,
		Literal: __obf_8374da3dda57f147.String,
		Base:    __obf_8374da3dda57f147.Base,
	}
	return __obf_bbf234a6ecd3f4e8, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_87dafa4bf99a9adb(__obf_ec144168e09b07ef Pos) (*StringLiteral, error) {
	__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindString); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_ff4fce983cc23596 := &StringLiteral{
		LiteralPos: __obf_ec144168e09b07ef,
		LiteralEnd: __obf_8374da3dda57f147.End,
		Literal:    __obf_8374da3dda57f147.String,
	}
	return __obf_ff4fce983cc23596, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_6a5d44fdbc4e11d3(__obf_ec144168e09b07ef Pos) (Literal, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindFloat):
		return __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString):
		return __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordNull):
		// accept the NULL keyword
		return &NullLiteral{NullPos: __obf_ec144168e09b07ef}, nil
	default:
		return nil, fmt.Errorf("expected <int>, <string> or keyword <NULL>, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
}

func (__obf_6c08726dd835665f *Parser) ParseNestedIdentifier(__obf_ec144168e09b07ef Pos) (*NestedIdentifier, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1e3d7715afb20d4e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1791852df6635ee2(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_1e3d7715afb20d4e != nil {
		return &NestedIdentifier{
			Ident:    __obf_db617a8291b612d1,
			DotIdent: __obf_1e3d7715afb20d4e,
		}, nil
	}
	return &NestedIdentifier{
		Ident: __obf_db617a8291b612d1,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8064f1f6302789da(__obf_ec144168e09b07ef Pos) (*FormatClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFormat) {
		return nil, nil // nolint
	}
	return __obf_6c08726dd835665f.__obf_6c4d07d1b2af80a1(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_6c4d07d1b2af80a1(__obf_ec144168e09b07ef Pos) (*FormatClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFormat); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_db627a7681ca5966, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &FormatClause{
		FormatPos: __obf_ec144168e09b07ef,
		Format:    __obf_db627a7681ca5966,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_5c3f2daaca0d7b82(__obf_f9df8023208e8f14 error) error {
	if __obf_f9df8023208e8f14 == nil {
		return nil
	}

	__obf_49a5756b701efd37 := 0
	__obf_45b9c150b55fd597 := 0

	for __obf_24e20f5c1f551690 := 0; __obf_24e20f5c1f551690 < int(__obf_6c08726dd835665f.Start()); __obf_24e20f5c1f551690++ {
		if __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_b4b276d1aca49bfe[__obf_24e20f5c1f551690] == '\n' {
			__obf_49a5756b701efd37++
			__obf_45b9c150b55fd597 = 0
		} else {
			__obf_45b9c150b55fd597++
		}
	}

	__obf_bf3d48fa80f10125 := strings.Split(__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_b4b276d1aca49bfe, "\n")
	var __obf_c8badf87dbef097b strings.Builder
	__obf_c8badf87dbef097b.WriteString(fmt.Sprintf("line %d:%d %s\n", __obf_49a5756b701efd37, __obf_45b9c150b55fd597, __obf_f9df8023208e8f14.Error()))
	for __obf_24e20f5c1f551690, __obf_a60933f3d7a1422f := range __obf_bf3d48fa80f10125 {
		if __obf_24e20f5c1f551690 == __obf_49a5756b701efd37 {
			__obf_c8badf87dbef097b.WriteString(__obf_a60933f3d7a1422f)
			__obf_c8badf87dbef097b.WriteByte('\n')
			for __obf_43c5af23a40588a8 := 0; __obf_43c5af23a40588a8 < __obf_45b9c150b55fd597; __obf_43c5af23a40588a8++ {
				__obf_c8badf87dbef097b.WriteByte(' ')
			}
			if __obf_6c08726dd835665f.__obf_558426060b1e63dd() != nil {
				__obf_c8badf87dbef097b.WriteString(strings.Repeat("^", len(__obf_6c08726dd835665f.__obf_558426060b1e63dd().String)))
			} else {
				__obf_c8badf87dbef097b.WriteString("^")
			}
			__obf_c8badf87dbef097b.WriteByte('\n')
		}
	}
	return errors.New(__obf_c8badf87dbef097b.String())
}

func (__obf_6c08726dd835665f *Parser) __obf_c5af6b98cf69daf8(__obf_ec144168e09b07ef Pos) (*RatioExpr, error) {
	__obf_9f79c4906984bcbb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_f067d12018f467bb *NumberLiteral
	if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindDiv) != nil {
		__obf_f067d12018f467bb, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	return &RatioExpr{
		Numerator:   __obf_9f79c4906984bcbb,
		Denominator: __obf_f067d12018f467bb,
	}, nil
}
