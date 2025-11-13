package __obf_5c48c36c492a1059

import (
	"fmt"
	"strings"
)

const (
	PrecedenceUnknown = iota
	PrecedenceOr
	PrecedenceAnd
	PrecedenceQuery
	PrecedenceNot
	PrecedenceGlobal
	PrecedenceIs
	PrecedenceCompare
	PrecedenceBetweenLike
	__obf_437a2fae047868d0
	PrecedenceAddSub
	PrecedenceMulDivMod
	PrecedenceBracket
	PrecedenceArrow
	PrecedenceDot
	PrecedenceDoubleColon
)

func (__obf_6c08726dd835665f *Parser) __obf_d61b327ae7f7e3de() int {
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOr):
		return PrecedenceOr
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAnd):
		return PrecedenceAnd
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIs):
		return PrecedenceIs
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordNot):
		return PrecedenceNot
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
		return PrecedenceDot
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDash):
		return PrecedenceDoubleColon
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindSingleEQ), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLT), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLE),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindGE), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindGT), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDoubleEQ),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindNE), __obf_6c08726dd835665f.__obf_cd8743658787109f("<>"):
		return PrecedenceCompare
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindPlus), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMinus):
		return PrecedenceAddSub
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMul), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDiv), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMod):
		return PrecedenceMulDivMod
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindArrow):
		return PrecedenceArrow
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBracket):
		return PrecedenceBracket
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDash):
		return PrecedenceDoubleColon
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
		return PrecedenceDot
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordBetween), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLike), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIlike):
		return PrecedenceBetweenLike
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIn):
		return __obf_437a2fae047868d0
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordGlobal):
		return PrecedenceGlobal
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindQuestionMark):
		return PrecedenceQuery
	default:
		return PrecedenceUnknown
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_3c24c78628cdc31d(__obf_59d5298954456b06 Expr, __obf_e6d580e832b546c6 int) (Expr, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindSingleEQ), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLT), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLE),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindGE), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindGT),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindNE), __obf_6c08726dd835665f.__obf_cd8743658787109f("<>"),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMinus), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindPlus), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMul),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDiv), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMod),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIn), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLike),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIlike), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAnd), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOr),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindArrow), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDoubleEQ):
		__obf_3174a0f40b54682f := __obf_6c08726dd835665f.__obf_558426060b1e63dd().ToString()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_6c08726dd835665f.Start(), __obf_e6d580e832b546c6)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &BinaryOperation{
			LeftExpr:  __obf_59d5298954456b06,
			Operation: TokenKind(__obf_3174a0f40b54682f),
			RightExpr: __obf_2c5865f3ba4d2fd7,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDash):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

		if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) && __obf_6c08726dd835665f.__obf_558426060b1e63dd().String == "Tuple" {
			__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			// it's a tuple type definition after "::" operator
			__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_944ccd9995f6cdd8(__obf_90fcaf5938886ced, __obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &BinaryOperation{
				LeftExpr:  __obf_59d5298954456b06,
				Operation: TokenKindDash,
				RightExpr: __obf_2c5865f3ba4d2fd7,
			}, nil
		}

		__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_6c08726dd835665f.Start(), __obf_e6d580e832b546c6)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &BinaryOperation{
			LeftExpr:  __obf_59d5298954456b06,
			Operation: TokenKindDash,
			RightExpr: __obf_2c5865f3ba4d2fd7,
		}, nil
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordBetween):
		return __obf_6c08726dd835665f.__obf_a9512722e1aa0576(__obf_59d5298954456b06)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordGlobal):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordIn) != nil {
			return nil, fmt.Errorf("expected IN after GLOBAL, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
		__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_6c08726dd835665f.Start(), __obf_e6d580e832b546c6)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &BinaryOperation{
			LeftExpr:  __obf_59d5298954456b06,
			Operation: "GLOBAL IN",
			RightExpr: __obf_2c5865f3ba4d2fd7,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		// access column with dot notation
		var __obf_2c5865f3ba4d2fd7 Expr
		var __obf_f9df8023208e8f14 error
		if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) {
			__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		} else {
			__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_b84915b7d75ca0c2(__obf_6c08726dd835665f.Start())
		}
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &IndexOperation{
			Object:    __obf_59d5298954456b06,
			Operation: TokenKindDot,
			Index:     __obf_2c5865f3ba4d2fd7,
		}, nil
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordNot):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIn):
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLike):
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIlike):
		default:
			return nil, fmt.Errorf("expected IN, LIKE or ILIKE after NOT, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordBetween) {
			return __obf_6c08726dd835665f.__obf_a9512722e1aa0576(__obf_59d5298954456b06)
		}
		__obf_3174a0f40b54682f := __obf_6c08726dd835665f.__obf_558426060b1e63dd().ToString()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_6c08726dd835665f.Start(), __obf_e6d580e832b546c6)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &BinaryOperation{
			LeftExpr:  __obf_59d5298954456b06,
			Operation: TokenKind("NOT " + __obf_3174a0f40b54682f),
			RightExpr: __obf_2c5865f3ba4d2fd7,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBracket):
		__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_75ce4859121bf521(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &ObjectParams{
			Object: __obf_59d5298954456b06,
			Params: __obf_6ca62ff461e61afc,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindQuestionMark):
		return __obf_6c08726dd835665f.__obf_2dc79f39b4fafa03(__obf_59d5298954456b06)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIs):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_701a4f7f9808ddd4 := __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNot)
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordNull); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_701a4f7f9808ddd4 {
			return &IsNotNullExpr{
				IsPos: __obf_6c08726dd835665f.Start(),
				Expr:  __obf_59d5298954456b06,
			}, nil
		}
		return &IsNullExpr{
			IsPos: __obf_6c08726dd835665f.Start(),
			Expr:  __obf_59d5298954456b06,
		}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_bbe9d05e9b95e288(__obf_ec144168e09b07ef Pos) (Expr, error) {
	return __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_ec144168e09b07ef, PrecedenceUnknown)
}

func (__obf_6c08726dd835665f *Parser) __obf_90b35e215ddb314a(__obf_ec144168e09b07ef Pos, __obf_e6d580e832b546c6 int) (Expr, error) {
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_088893f5f0f59d4d(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
		__obf_5cf09236a64cb4a7 := __obf_6c08726dd835665f.__obf_d61b327ae7f7e3de()
		if __obf_5cf09236a64cb4a7 <= __obf_e6d580e832b546c6 {
			return __obf_59d5298954456b06, nil
		}
		// parse binary operation
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_3c24c78628cdc31d(__obf_59d5298954456b06, __obf_5cf09236a64cb4a7)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	return __obf_59d5298954456b06, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_2dc79f39b4fafa03(__obf_93d06e0d10537d84 Expr) (*TernaryOperation, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindQuestionMark); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_f3e91b4e0ffe78d3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindColon); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_01a9d7f9e72d5ad4, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &TernaryOperation{
		Condition: __obf_93d06e0d10537d84,
		TrueExpr:  __obf_f3e91b4e0ffe78d3,
		FalseExpr: __obf_01a9d7f9e72d5ad4,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8590bf07d28ed0d0(__obf_ec144168e09b07ef Pos) (*ExtractExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExtract); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// parse interval
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if !__obf_898bf399228fe6a2.Contains(strings.ToUpper(__obf_db617a8291b612d1.Name)) {
		return nil, fmt.Errorf("unknown interval type: <%q>", __obf_db617a8291b612d1.Name)
	}

	__obf_1a0dab97d209ab72 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFrom); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ExtractExpr{
		ExtractPos: __obf_ec144168e09b07ef,
		Interval:   __obf_db617a8291b612d1,
		FromPos:    __obf_1a0dab97d209ab72,
		FromExpr:   __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_088893f5f0f59d4d(__obf_ec144168e09b07ef Pos) (Expr, error) {
	__obf_3174a0f40b54682f := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindPlus),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindMinus),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordNot):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	default:
		return __obf_6c08726dd835665f.__obf_aeb71c3dde22c767(__obf_ec144168e09b07ef)
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_aeb71c3dde22c767(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &UnaryExpr{
		UnaryPos: __obf_ec144168e09b07ef,
		Kind:     TokenKind(__obf_3174a0f40b54682f.ToString()),
		Expr:     __obf_59d5298954456b06,
	}, nil

}

func (__obf_6c08726dd835665f *Parser) __obf_f65c202e9bf66486(__obf_6e0d357bd2f4b91d TokenKind) bool {
	if __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
		return false
	}
	__obf_b3c45e8c9bf6beeb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6()
	if __obf_f9df8023208e8f14 != nil || __obf_b3c45e8c9bf6beeb == nil {
		return false
	}
	return __obf_b3c45e8c9bf6beeb.Kind == __obf_6e0d357bd2f4b91d
}

func (__obf_6c08726dd835665f *Parser) __obf_778bc8f2bc22bb87(__obf_6faea1d9e070bb23 string) bool {
	if __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
		return false
	}
	__obf_b3c45e8c9bf6beeb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6()
	if __obf_f9df8023208e8f14 != nil || __obf_b3c45e8c9bf6beeb == nil {
		return false
	}
	return __obf_b3c45e8c9bf6beeb.Kind == TokenKindKeyword && strings.EqualFold(__obf_b3c45e8c9bf6beeb.String, __obf_6faea1d9e070bb23)
}

func (__obf_6c08726dd835665f *Parser) __obf_aeb71c3dde22c767(__obf_ec144168e09b07ef Pos) (Expr, error) { //nolint:funlen
	// Should parse the keyword as an identifier if the keyword is followed by one of comma, `AS`.
	// For example: `SELECT 1 as interval GROUP BY interval` is a valid syntax in ClickHouse.
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindKeyword) && (__obf_6c08726dd835665f.__obf_f65c202e9bf66486(TokenKindComma) || __obf_6c08726dd835665f.__obf_778bc8f2bc22bb87(KeywordAs)) {
		return __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	}
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordInterval):
		return __obf_6c08726dd835665f.__obf_93ce380cba8e0cf6(true)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDate), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTimestamp):
		__obf_c392d7601d5cd47a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_c392d7601d5cd47a != nil && __obf_c392d7601d5cd47a.Kind == TokenKindString {
			return __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
		}
		return __obf_6c08726dd835665f.__obf_db52c0e877e60ca1(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCast):
		return __obf_6c08726dd835665f.__obf_4cb284faefaa05d2(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCase):
		return __obf_6c08726dd835665f.__obf_422d987ed448e932(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordExtract):
		return __obf_6c08726dd835665f.__obf_8590bf07d28ed0d0(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		return __obf_6c08726dd835665f.__obf_db52c0e877e60ca1(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString): // string literal
		return __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt),
		__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindFloat): // number literal
		return __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
		if __obf_2cc96c749bbe7c57, _ := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6(); __obf_2cc96c749bbe7c57 != nil {
			if __obf_2cc96c749bbe7c57.Kind == TokenKindKeyword && strings.EqualFold(__obf_2cc96c749bbe7c57.String, KeywordSelect) {
				return __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_ec144168e09b07ef)
			}
		}
		return __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_cd8743658787109f("*"):
		return __obf_6c08726dd835665f.__obf_f973884475967b90(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBracket):
		return __obf_6c08726dd835665f.__obf_75ce4859121bf521(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBrace):
		// The map literal string also starts with '{', so we need to check the next token
		// to determine if it is a map literal or a query param.
		if __obf_6c08726dd835665f.__obf_f65c202e9bf66486(TokenKindIdent) {
			return __obf_6c08726dd835665f.__obf_5806748fd55940f6(__obf_6c08726dd835665f.Start())
		}
		return __obf_6c08726dd835665f.__obf_9bd54ca82692a592(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
		return __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindQuestionMark):
		// Placeholder `?`
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return &PlaceHolder{
			PlaceholderPos: __obf_ec144168e09b07ef,
			PlaceHolderEnd: __obf_ec144168e09b07ef,
			Type:           string(TokenKindQuestionMark),
		}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_4cb284faefaa05d2(__obf_ec144168e09b07ef Pos) (Expr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCast); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_aeb71c3dde22c767(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_7b2d833cf7e412ce string
	__obf_fa37f74eac3da7a1 := __obf_6c08726dd835665f.Start()
	switch {
	// CAST(x, T) and CAST(x AS T) are equivalent
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAs), __obf_6c08726dd835665f.__obf_cd8743658787109f(","):
		__obf_7b2d833cf7e412ce = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	default:
		return nil, fmt.Errorf("expected AS or , but got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}

	var __obf_a70826e950be6e1a Expr
	// CAST(1 AS 'Float') or CAST(1 AS Float) are equivalent
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString) {
		__obf_a70826e950be6e1a, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
	} else {
		__obf_a70826e950be6e1a, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bfc15a102f6384c3(__obf_6c08726dd835665f.Start())
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &CastExpr{
		CastPos:   __obf_ec144168e09b07ef,
		AsPos:     __obf_fa37f74eac3da7a1,
		Separator: __obf_7b2d833cf7e412ce,
		Expr:      __obf_dbeef39b9d00cf40,
		AsType:    __obf_a70826e950be6e1a,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_cb809d4ea5b3fda3(__obf_ec144168e09b07ef Pos) (*ColumnExprList, error) {
	return __obf_6c08726dd835665f.__obf_8091789a4cdb0bb6(TokenKindRParen, __obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_1624cc58921f7896(__obf_ec144168e09b07ef Pos) (*ColumnExprList, error) {
	return __obf_6c08726dd835665f.__obf_8091789a4cdb0bb6(TokenKindRBracket, __obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_be23d422ad6b34a4(__obf_ec144168e09b07ef Pos) (*ColumnExprList, error) {
	return __obf_6c08726dd835665f.__obf_8091789a4cdb0bb6("", __obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_8091789a4cdb0bb6(__obf_4592ab884ed2987d TokenKind, __obf_ec144168e09b07ef Pos) (*ColumnExprList, error) {
	__obf_b3fd3f9f243f3eff := &ColumnExprList{
		ListPos: __obf_ec144168e09b07ef,
		ListEnd: __obf_ec144168e09b07ef,
	}
	__obf_b3fd3f9f243f3eff.HasDistinct = __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDistinct)
	__obf_06ea6ac4f4c095b6 := make([]Expr, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() || __obf_6c08726dd835665f.__obf_558426060b1e63dd() != nil {
		if __obf_4592ab884ed2987d != "" && __obf_6c08726dd835665f.__obf_cd8743658787109f(__obf_4592ab884ed2987d) {
			break
		}
		__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9313b53838e90258(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_dbeef39b9d00cf40 == nil {
			break
		}
		__obf_06ea6ac4f4c095b6 = append(__obf_06ea6ac4f4c095b6, __obf_dbeef39b9d00cf40)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	__obf_b3fd3f9f243f3eff.Items = __obf_06ea6ac4f4c095b6
	if len(__obf_06ea6ac4f4c095b6) > 0 {
		__obf_b3fd3f9f243f3eff.ListEnd = __obf_06ea6ac4f4c095b6[len(__obf_06ea6ac4f4c095b6)-1].End()
	}
	return __obf_b3fd3f9f243f3eff, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_080da970234821e6() ([]*SelectItem, error) {
	__obf_0f7c8222f0c39543 := make([]*SelectItem, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() || __obf_6c08726dd835665f.__obf_558426060b1e63dd() != nil {
		__obf_4308aabfc04bffe5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e6836ff79beb67b1()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_4308aabfc04bffe5 == nil {
			break
		}
		__obf_0f7c8222f0c39543 = append(__obf_0f7c8222f0c39543, __obf_4308aabfc04bffe5)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	return __obf_0f7c8222f0c39543, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_93ce380cba8e0cf6(__obf_51fde7d86988a924 bool) (*IntervalExpr, error) {
	var __obf_e7fe87f88ae368b2 Pos
	if __obf_51fde7d86988a924 {
		__obf_e7fe87f88ae368b2 = __obf_6c08726dd835665f.Start()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordInterval); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_b27d9c5543773d14, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if !__obf_898bf399228fe6a2.Contains(strings.ToUpper(__obf_b27d9c5543773d14.Name)) {
		return nil, fmt.Errorf("unknown interval type: <%q>", __obf_b27d9c5543773d14.Name)
	}
	return &IntervalExpr{
		IntervalPos: __obf_e7fe87f88ae368b2,
		Expr:        __obf_59d5298954456b06,
		Unit:        __obf_b27d9c5543773d14,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_6eb045e39e101e05(_ Pos) (*FunctionExpr, error) {
	// parse function name
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	// parse function params
	var __obf_6ca62ff461e61afc *ParamExprList
	if strings.EqualFold(__obf_90fcaf5938886ced.Name, KeywordCurrentTimestamp) {
		if !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
			return &FunctionExpr{
				Name: __obf_90fcaf5938886ced,
			}, nil
		}
	}
	__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &FunctionExpr{
		Name:   __obf_90fcaf5938886ced,
		Params: __obf_6ca62ff461e61afc,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ed3627abfb707c24(__obf_ec144168e09b07ef Pos) (*ColumnArgList, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_deabca8d5fb95966 := __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDistinct)

	var __obf_1d87c35fe5483443 []Expr
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindRParen) {
		__obf_38c6c44eb0a21d0d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_1d87c35fe5483443 = append(__obf_1d87c35fe5483443, __obf_38c6c44eb0a21d0d)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ColumnArgList{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Distinct:      __obf_deabca8d5fb95966,
		Items:         __obf_1d87c35fe5483443,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_97a49caaeb662026(__obf_ec144168e09b07ef Pos) (*ParamExprList, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cb809d4ea5b3fda3(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_c0202dab0ed2c016 := &ParamExprList{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Items:         __obf_6ca62ff461e61afc,
	}

	// For some aggregate functions might support parametric arguments:
	// e.g. QUANTILE(0.5)(x) or QUANTILE(0.5, 0.9)(x).
	// So we need to have a check if there is another argument list with detecting the left bracket.
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		__obf_ea271520acb6205e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_ed3627abfb707c24(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_c0202dab0ed2c016.ColumnArgList = __obf_ea271520acb6205e
	}
	return __obf_c0202dab0ed2c016, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_9bd54ca82692a592(__obf_ec144168e09b07ef Pos) (*MapLiteral, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLBrace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_f45a60f0bb56ec5e := make([]KeyValue, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindRBrace) {
		__obf_736f6a0aaa90e680, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindColon); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_f45a60f0bb56ec5e = append(__obf_f45a60f0bb56ec5e, KeyValue{
			Key:   *__obf_736f6a0aaa90e680,
			Value: __obf_50a706eded5ff2cb,
		})
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	__obf_caea7d3aa665d740 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRBrace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &MapLiteral{
		LBracePos: __obf_ec144168e09b07ef,
		RBracePos: __obf_caea7d3aa665d740,
		KeyValues: __obf_f45a60f0bb56ec5e,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_5806748fd55940f6(__obf_ec144168e09b07ef Pos) (*QueryParam, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLBrace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindColon); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_525792c9e55240e9, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bfc15a102f6384c3(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_caea7d3aa665d740 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRBrace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &QueryParam{
		LBracePos: __obf_ec144168e09b07ef,
		RBracePos: __obf_caea7d3aa665d740,
		Name:      __obf_db617a8291b612d1,
		Type:      __obf_525792c9e55240e9,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_75ce4859121bf521(__obf_ec144168e09b07ef Pos) (*ArrayParamList, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLBracket); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1624cc58921f7896(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_35e93af0b13b523c := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRBracket); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ArrayParamList{
		LeftBracketPos:  __obf_ec144168e09b07ef,
		RightBracketPos: __obf_35e93af0b13b523c,
		Items:           __obf_6ca62ff461e61afc,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_9313b53838e90258(__obf_ec144168e09b07ef Pos) (*ColumnExpr, error) {
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_d48d0df200f0f844 *Ident
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_d48d0df200f0f844, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	return &ColumnExpr{
		Expr:  __obf_59d5298954456b06,
		Alias: __obf_d48d0df200f0f844,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_e6836ff79beb67b1() (*SelectItem, error) {
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_55de36ec5fba2b70 := make([]*FunctionExpr, 0)
	for {
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordExcept) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordApply) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordReplace) {
			__obf_6b5b9116b4bb5d66, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6eb045e39e101e05(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6b5b9116b4bb5d66)
		} else {
			break
		}
	}

	var __obf_d48d0df200f0f844 *Ident
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_d48d0df200f0f844, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	} else {
		__obf_d48d0df200f0f844 = __obf_6c08726dd835665f.__obf_8f4583262da9b6cc()
	}

	return &SelectItem{
		Expr:      __obf_59d5298954456b06,
		Modifiers: __obf_55de36ec5fba2b70,
		Alias:     __obf_d48d0df200f0f844,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_422d987ed448e932(__obf_ec144168e09b07ef Pos) (*CaseExpr, error) {
	// CASE expr
	__obf_f62b40b9046f0ca4 := &CaseExpr{CasePos: __obf_ec144168e09b07ef}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCase); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// case expr is optional
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWhen) {
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_f62b40b9046f0ca4.Expr = __obf_59d5298954456b06
	}

	// WHEN expr THEN expr
	__obf_b4408530dfad2857 := make([]*WhenClause, 0)
	for __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWhen) {
		__obf_99a947475e5e782b := __obf_6c08726dd835665f.Start()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_8fd9c1d82caf1a0a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_8326c73ff26f9391 := __obf_6c08726dd835665f.Start()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordThen); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_9f683a90be2c9561, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_b4408530dfad2857 = append(__obf_b4408530dfad2857, &WhenClause{
			WhenPos: __obf_99a947475e5e782b,
			ThenPos: __obf_8326c73ff26f9391,
			When:    __obf_8fd9c1d82caf1a0a,
			Then:    __obf_9f683a90be2c9561,
		})
	}
	__obf_f62b40b9046f0ca4.Whens = __obf_b4408530dfad2857

	// ELSE expr
	__obf_adb6bd0ec0bd8515 := __obf_6c08726dd835665f.Start()
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordElse) {
		__obf_1b7b45f107ea3c90, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_f62b40b9046f0ca4.ElsePos = __obf_adb6bd0ec0bd8515
		__obf_f62b40b9046f0ca4.Else = __obf_1b7b45f107ea3c90
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordEnd); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return __obf_f62b40b9046f0ca4, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_bfc15a102f6384c3(_ Pos) (ColumnType, error) { // nolint:funlen
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindLParen) != nil {
		switch {
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
			switch __obf_db617a8291b612d1.Name {
			case "Nested":
				return __obf_6c08726dd835665f.__obf_944ccd9995f6cdd8(__obf_db617a8291b612d1, __obf_6c08726dd835665f.Start())
			case "JSON":
				return __obf_6c08726dd835665f.__obf_fe020895d21be47a(__obf_db617a8291b612d1, __obf_6c08726dd835665f.Start())
			default:
				return __obf_6c08726dd835665f.__obf_8453e9c4f3b9f1c0(__obf_db617a8291b612d1, __obf_6c08726dd835665f.Start())
			}
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString):
			if __obf_5dd737481f2df8a6, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6(); __obf_f9df8023208e8f14 == nil && __obf_5dd737481f2df8a6.Kind == TokenKindSingleEQ {
				// enum values
				return __obf_6c08726dd835665f.__obf_88351ac709bcafaf(__obf_db617a8291b612d1, __obf_6c08726dd835665f.Start())
			}
			// like Datetime('Asia/Dubai')
			return __obf_6c08726dd835665f.__obf_d4b731c9d1dfbda5(__obf_db617a8291b612d1, __obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindFloat):
			// fixed size
			return __obf_6c08726dd835665f.__obf_d4b731c9d1dfbda5(__obf_db617a8291b612d1, __obf_6c08726dd835665f.Start())
		default:
			return nil, fmt.Errorf("unexpected token kind: %v", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
	}
	return &ScalarType{Name: __obf_db617a8291b612d1}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c91e4458a3910241(_ Pos) (Expr, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &PropertyType{
		Name: __obf_db617a8291b612d1,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8453e9c4f3b9f1c0(__obf_90fcaf5938886ced *Ident, __obf_ec144168e09b07ef Pos) (*ComplexType, error) {
	__obf_f07060fef99e9204 := make([]ColumnType, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindRParen) {
		__obf_b3e453939bc4366c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bfc15a102f6384c3(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_f07060fef99e9204 = append(__obf_f07060fef99e9204, __obf_b3e453939bc4366c)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ComplexType{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Name:          __obf_90fcaf5938886ced,
		Params:        __obf_f07060fef99e9204,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_88351ac709bcafaf(__obf_90fcaf5938886ced *Ident, __obf_ec144168e09b07ef Pos) (*EnumType, error) {
	__obf_eabb2acfbabfed19 := &EnumType{
		Name:    __obf_90fcaf5938886ced,
		ListPos: __obf_ec144168e09b07ef,
		Values:  make([]EnumValue, 0),
	}
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindRParen) {
		__obf_44ed2e814aaee279, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_697ade1f87e302cb(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_44ed2e814aaee279 == nil {
			break
		}
		__obf_eabb2acfbabfed19.Values = append(__obf_eabb2acfbabfed19.Values, *__obf_44ed2e814aaee279)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	if len(__obf_eabb2acfbabfed19.Values) > 0 {
		__obf_eabb2acfbabfed19.ListEnd = __obf_eabb2acfbabfed19.Values[len(__obf_eabb2acfbabfed19.Values)-1].Value.NumEnd
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return __obf_eabb2acfbabfed19, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_d4b731c9d1dfbda5(__obf_90fcaf5938886ced *Ident, __obf_ec144168e09b07ef Pos) (*TypeWithParams, error) {
	__obf_6ca62ff461e61afc := make([]Literal, 0)
	__obf_06e176fe747e32d2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6a5d44fdbc4e11d3(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_6ca62ff461e61afc = append(__obf_6ca62ff461e61afc, __obf_06e176fe747e32d2)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_e83989e56dfe4e56, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6a5d44fdbc4e11d3(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_6ca62ff461e61afc = append(__obf_6ca62ff461e61afc, __obf_e83989e56dfe4e56)
	}

	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &TypeWithParams{
		Name:          __obf_90fcaf5938886ced,
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Params:        __obf_6ca62ff461e61afc,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_a1ca822cc209d685() (*JSONPath, error) {
	__obf_44f8b3009f09d991 := make([]*Ident, 0)
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_44f8b3009f09d991 = append(__obf_44f8b3009f09d991, __obf_db617a8291b612d1)

	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindDot) != nil {
		__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_44f8b3009f09d991 = append(__obf_44f8b3009f09d991, __obf_db617a8291b612d1)
	}
	return &JSONPath{
		Idents: __obf_44f8b3009f09d991,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_2b65811d98061bd4(__obf_ec144168e09b07ef Pos) (*JSONOption, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindSingleEQ); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch __obf_db617a8291b612d1.Name {
	case "max_dynamic_types":
		__obf_bbf234a6ecd3f4e8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &JSONOption{MaxDynamicTypes: __obf_bbf234a6ecd3f4e8}, nil
	case "max_dynamic_paths":
		__obf_bbf234a6ecd3f4e8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &JSONOption{MaxDynamicPaths: __obf_bbf234a6ecd3f4e8}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_bb6bcb03ff2ef017() (*JSONOption, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSkip):
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRegexp) {
			__obf_12bfc715ee134191, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &JSONOption{
				SkipRegex: __obf_12bfc715ee134191,
			}, nil
		}
		__obf_152ddd729590f898, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_a1ca822cc209d685()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &JSONOption{
			SkipPath: __obf_152ddd729590f898,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		return __obf_6c08726dd835665f.__obf_2b65811d98061bd4(__obf_6c08726dd835665f.Start())
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_fe020895d21be47a(__obf_90fcaf5938886ced *Ident, __obf_ec144168e09b07ef Pos) (*JSONType, error) {
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		return &JSONType{Name: __obf_90fcaf5938886ced}, nil
	}

	__obf_3f24e14dec29a69e := make([]*JSONOption, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindRParen) {
		__obf_254a9a40989ac428, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bb6bcb03ff2ef017()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3f24e14dec29a69e = append(__obf_3f24e14dec29a69e, __obf_254a9a40989ac428)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(",") == nil {
			break
		}
	}

	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &JSONType{
		Name: __obf_90fcaf5938886ced,
		Options: &JSONOptions{
			LParen: __obf_ec144168e09b07ef,
			RParen: __obf_bfebc13473c79647,
			Items:  __obf_3f24e14dec29a69e,
		},
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_944ccd9995f6cdd8(__obf_90fcaf5938886ced *Ident, __obf_ec144168e09b07ef Pos) (*NestedType, error) {
	__obf_21d099fed1f769ef, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f5dc09f1c090a072()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &NestedType{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Name:          __obf_90fcaf5938886ced,
		Columns:       __obf_21d099fed1f769ef,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_017aa8e6179c5f09(__obf_ec144168e09b07ef Pos) (*CompressionCodec, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCodec) {
		return nil, nil // nolint
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// parse codec name
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	// parse DELTA if  CODEC(Delta, ZSTD(1))
	// or CODEC(Delta(9), ZSTD(1)) or CODEC(T64, ZSTD(1))
	var __obf_9da5dae41c8bab00 *Ident
	var __obf_dff6c4596be71162 *NumberLiteral
	switch strings.ToUpper(__obf_90fcaf5938886ced.Name) {
	case "DELTA", "DOUBLEDELTA", "T64", "GORILLA":
		__obf_9da5dae41c8bab00 = __obf_90fcaf5938886ced
		// try parse delta level
		__obf_dff6c4596be71162, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_e53b174e81fd448d(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		// consume comma
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindComma); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	var __obf_e1e32324c8896b5e *NumberLiteral
	// TODO: check if the codec name is valid
	switch strings.ToUpper(__obf_90fcaf5938886ced.Name) {
	case "ZSTD", "LZ4HC", "LH4":
		__obf_e1e32324c8896b5e, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_e53b174e81fd448d(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.End()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &CompressionCodec{
		CodecPos:      __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Type:          __obf_9da5dae41c8bab00,
		TypeLevel:     __obf_dff6c4596be71162,
		Name:          __obf_90fcaf5938886ced,
		Level:         __obf_e1e32324c8896b5e,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_697ade1f87e302cb(__obf_ec144168e09b07ef Pos) (*EnumValue, error) {
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindSingleEQ); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &EnumValue{
		Name:  __obf_90fcaf5938886ced,
		Value: __obf_50a706eded5ff2cb,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f973884475967b90(__obf_ec144168e09b07ef Pos) (*Ident, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a("*"); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &Ident{
		__obf_90a4bf0f7d565865: __obf_ec144168e09b07ef,
		__obf_4806eb5085216a49: __obf_ec144168e09b07ef,
		Name:                   "*",
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_e53b174e81fd448d(__obf_ec144168e09b07ef Pos) (*NumberLiteral, error) {
	if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindLParen) == nil {
		return nil, nil // nolint
	}

	__obf_fcd8ad1560a7ee8e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return __obf_fcd8ad1560a7ee8e, nil
}
