package __obf_5c48c36c492a1059

import (
	"errors"
	"fmt"
)

func (__obf_6c08726dd835665f *Parser) __obf_467482170633e889(__obf_ec144168e09b07ef Pos) (*WithClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWith) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_3273a2deede36f12(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_3273a2deede36f12(__obf_ec144168e09b07ef Pos) (*WithClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordWith); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_afeed81c252ef7cd, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4e8a53ed4cbd2d38(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_9b6437dd5efdd2c1 := []*CTEStmt{__obf_afeed81c252ef7cd}
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_afeed81c252ef7cd, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4e8a53ed4cbd2d38(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_9b6437dd5efdd2c1 = append(__obf_9b6437dd5efdd2c1, __obf_afeed81c252ef7cd)
	}

	return &WithClause{
		WithPos: __obf_ec144168e09b07ef,
		CTEs:    __obf_9b6437dd5efdd2c1,
		EndPos:  __obf_9b6437dd5efdd2c1[len(__obf_9b6437dd5efdd2c1)-1].End(),
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_9958c60ea07247a7(__obf_ec144168e09b07ef Pos) (*TopClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTop) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_fc2e660612513edd(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_fc2e660612513edd(__obf_ec144168e09b07ef Pos) (*TopClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTop); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_bbf234a6ecd3f4e8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_05f52141a2950059 := __obf_bbf234a6ecd3f4e8.End()

	__obf_52b497e0d50e9c2e := false
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordWith) {
		__obf_05f52141a2950059 = __obf_6c08726dd835665f.End()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTies); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_52b497e0d50e9c2e = true
	}
	return &TopClause{
		TopPos:   __obf_ec144168e09b07ef,
		TopEnd:   __obf_05f52141a2950059,
		Number:   __obf_bbf234a6ecd3f4e8,
		WithTies: __obf_52b497e0d50e9c2e,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f1cb360d4a0dc110(__obf_ec144168e09b07ef Pos) (*FromClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFrom) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_c9d6900be0d93699(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_c9d6900be0d93699(__obf_ec144168e09b07ef Pos) (*FromClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFrom); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_a67fd470d57b97e2(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &FromClause{
		FromPos: __obf_ec144168e09b07ef,
		Expr:    __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8bd03e3ad641eba6(__obf_ec144168e09b07ef Pos) (Expr, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOn):
		__obf_b3fd3f9f243f3eff, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &OnClause{
			OnPos: __obf_ec144168e09b07ef,
			On:    __obf_b3fd3f9f243f3eff,
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordUsing):
		__obf_ccffe79385c42c27 := __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindLParen) != nil
		__obf_b3fd3f9f243f3eff, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cb809d4ea5b3fda3(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_ccffe79385c42c27 {
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
		}
		return &UsingClause{
			UsingPos: __obf_ec144168e09b07ef,
			Using:    __obf_b3fd3f9f243f3eff,
		}, nil
	}
	return nil, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_440527479c6cd3e0(_ Pos) []string {
	var __obf_55de36ec5fba2b70 []string
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCross): // cross join
		__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, KeywordCross)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAny), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAll):
		__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFull) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLeft) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRight) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordInner) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOuter) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSemi), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAsof):
		__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLeft) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRight) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOuter) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordInner):
		__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAll) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAny) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAsof) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLeft), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRight):
		__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOuter) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSemi) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAnti) ||
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAny) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAll) ||
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAsof) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordArray) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFull):
		__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOuter) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAll) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAny) {
			__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}
	}
	return __obf_55de36ec5fba2b70
}

func (__obf_6c08726dd835665f *Parser) __obf_9833e1396c53c2ea(_ Pos) (Expr, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
		__obf_407a87adc1a48afa, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cdb0bfce789f394d(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_72000b815a469a34 := __obf_407a87adc1a48afa.End()

		__obf_f1f990a461a0c267 := __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFinal)
		if __obf_f1f990a461a0c267 {
			__obf_72000b815a469a34 = __obf_6c08726dd835665f.End()
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		}

		__obf_413a90094c89f5d5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_20ef451731c0900a(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_413a90094c89f5d5 != nil {
			__obf_72000b815a469a34 = __obf_413a90094c89f5d5.End()
		}
		return &JoinTableExpr{
			Table:        __obf_407a87adc1a48afa,
			SampleRatio:  __obf_413a90094c89f5d5,
			HasFinal:     __obf_f1f990a461a0c267,
			StatementEnd: __obf_72000b815a469a34,
		}, nil
	default:
		return nil, fmt.Errorf("expected table name or subquery, got %s", fmt.Sprintf("%v", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61()))
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_cdb87edcacce1530(__obf_ec144168e09b07ef Pos) (__obf_59d5298954456b06 Expr, __obf_f9df8023208e8f14 error) {
	var __obf_2c5865f3ba4d2fd7 Expr
	var __obf_55de36ec5fba2b70 []string
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordGlobal):
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordLocal):
	case __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil:
		return __obf_6c08726dd835665f.__obf_a67fd470d57b97e2(__obf_6c08726dd835665f.Start())
	default:
		__obf_55de36ec5fba2b70 = __obf_6c08726dd835665f.__obf_440527479c6cd3e0(__obf_6c08726dd835665f.Start())
	}

	if len(__obf_55de36ec5fba2b70) != 0 && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordJoin) {
		return nil, fmt.Errorf("expected JOIN, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordJoin) {
		return nil, nil
	}

	__obf_55de36ec5fba2b70 = append(__obf_55de36ec5fba2b70, KeywordJoin)
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_9833e1396c53c2ea(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_be0f3af97ea923a2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8bd03e3ad641eba6(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// try parse next join
	__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_cdb87edcacce1530(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &JoinExpr{
		JoinPos:     __obf_ec144168e09b07ef,
		Left:        __obf_59d5298954456b06,
		Right:       __obf_2c5865f3ba4d2fd7,
		Modifiers:   __obf_55de36ec5fba2b70,
		Constraints: __obf_be0f3af97ea923a2,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_a67fd470d57b97e2(__obf_ec144168e09b07ef Pos) (__obf_59d5298954456b06 Expr, __obf_f9df8023208e8f14 error) {
	if __obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_9833e1396c53c2ea(__obf_6c08726dd835665f.Start()); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_2c5865f3ba4d2fd7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cdb87edcacce1530(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_2c5865f3ba4d2fd7 == nil {
		return __obf_59d5298954456b06, nil
	}
	return &JoinExpr{
		JoinPos: __obf_ec144168e09b07ef,
		Left:    __obf_59d5298954456b06,
		Right:   __obf_2c5865f3ba4d2fd7,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_cdb0bfce789f394d(__obf_ec144168e09b07ef Pos) (*TableExpr, error) {
	var __obf_59d5298954456b06 Expr
	var __obf_f9df8023208e8f14 error
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		// table name
		__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		// it's a table name
		if __obf_14b83a20885153f0.Schema != nil || !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) { // Schema.table
			__obf_59d5298954456b06 = __obf_14b83a20885153f0
		} else {
			// table function expr
			__obf_8c957b9b20b4ec05, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5260205578d58610(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_59d5298954456b06 = &TableFunctionExpr{
				Name: __obf_14b83a20885153f0.Table,
				Args: __obf_8c957b9b20b4ec05,
			}
		}
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
	default:
		return nil, errors.New("expect table name or subquery")
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_17f2dd26a9792002 := __obf_59d5298954456b06.End()
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_d48d0df200f0f844, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_59d5298954456b06 = &AliasExpr{
			Expr:     __obf_59d5298954456b06,
			AliasPos: __obf_d48d0df200f0f844.Start(),
			Alias:    __obf_d48d0df200f0f844,
		}
		__obf_17f2dd26a9792002 = __obf_59d5298954456b06.End()
	} else if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) && __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61() != TokenKindKeyword {
		__obf_d48d0df200f0f844, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_59d5298954456b06 = &AliasExpr{
			Expr:     __obf_59d5298954456b06,
			AliasPos: __obf_d48d0df200f0f844.Start(),
			Alias:    __obf_d48d0df200f0f844,
		}
		__obf_17f2dd26a9792002 = __obf_59d5298954456b06.End()
	}

	__obf_1c78e98c7857f061 := false
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordFinal) {
		switch __obf_59d5298954456b06.(type) {
		case *TableFunctionExpr:
			return nil, errors.New("table function doesn't support FINAL")
		case *SelectQuery:
			return nil, errors.New("subquery doesn't support FINAL")
		}
		__obf_1c78e98c7857f061 = true
		__obf_17f2dd26a9792002 = __obf_59d5298954456b06.End()
	}

	return &TableExpr{
		TablePos: __obf_ec144168e09b07ef,
		TableEnd: __obf_17f2dd26a9792002,
		Expr:     __obf_59d5298954456b06,
		HasFinal: __obf_1c78e98c7857f061,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_4fa84c482d9d2c36(__obf_ec144168e09b07ef Pos) (*PrewhereClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPrewhere) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_9ab95405e46206e8(__obf_ec144168e09b07ef)
}
func (__obf_6c08726dd835665f *Parser) __obf_9ab95405e46206e8(__obf_ec144168e09b07ef Pos) (*PrewhereClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordPrewhere); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &PrewhereClause{
		PrewherePos: __obf_ec144168e09b07ef,
		Expr:        __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_644c7856fb96fec9(__obf_ec144168e09b07ef Pos) (*WhereClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWhere) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_dd088f59f61c8259(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_dd088f59f61c8259(__obf_ec144168e09b07ef Pos) (*WhereClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordWhere); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &WhereClause{
		WherePos: __obf_ec144168e09b07ef,
		Expr:     __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8922a329206ac36e(__obf_ec144168e09b07ef Pos) (*GroupByClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordGroup) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_54cb17dbde552572(__obf_ec144168e09b07ef)
}

// syntax: groupByClause? (WITH (CUBE | ROLLUP))? (WITH TOTALS)?
func (__obf_6c08726dd835665f *Parser) __obf_54cb17dbde552572(__obf_ec144168e09b07ef Pos) (*GroupByClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordGroup); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_59d5298954456b06 Expr
	var __obf_f9df8023208e8f14 error
	__obf_45cdb8377b43cb69 := ""
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCube) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRollup):
		__obf_45cdb8377b43cb69 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordGrouping, KeywordSets):
		__obf_45cdb8377b43cb69 = "GROUPING SETS"
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAll):
		__obf_45cdb8377b43cb69 = "ALL"
	default:
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_cb809d4ea5b3fda3(__obf_6c08726dd835665f.Start())
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_9eb9c6048386a3ff := &GroupByClause{
		GroupByPos:    __obf_ec144168e09b07ef,
		AggregateType: __obf_45cdb8377b43cb69,
		Expr:          __obf_59d5298954456b06,
	}

	// parse WITH CUBE, ROLLUP, TOTALS
	for __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordWith) {
		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCube):
			__obf_9eb9c6048386a3ff.WithCube = true
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRollup):
			__obf_9eb9c6048386a3ff.WithRollup = true
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTotals):
			__obf_9eb9c6048386a3ff.WithTotals = true
		default:
			return nil, fmt.Errorf("expected CUBE, ROLLUP or TOTALS, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
	}
	__obf_9eb9c6048386a3ff.GroupByEnd = __obf_6c08726dd835665f.Start()

	return __obf_9eb9c6048386a3ff, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_733ea0f97d6bb674(__obf_ec144168e09b07ef Pos) (*LimitClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLimit) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_8b1ee7b41c64fb10(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_8b1ee7b41c64fb10(__obf_ec144168e09b07ef Pos) (*LimitClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordLimit); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_cc5f46e872c8b6d2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_7dcd4bfa940df213 Expr
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOffset) {
		__obf_7dcd4bfa940df213, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	} else if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_7dcd4bfa940df213 = __obf_cc5f46e872c8b6d2
		__obf_cc5f46e872c8b6d2, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &LimitClause{
		LimitPos: __obf_ec144168e09b07ef,
		Limit:    __obf_cc5f46e872c8b6d2,
		Offset:   __obf_7dcd4bfa940df213,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_01637892b214f64f(__obf_ec144168e09b07ef Pos) (Expr, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLimit) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_67617c797ca4c551(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_a9512722e1aa0576(__obf_59d5298954456b06 Expr) (*BetweenClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBetween); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_5453b4877060f29c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_6c08726dd835665f.Start(), PrecedenceBetweenLike)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_82673cabd01c0c6e := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAnd); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_a76aa2b1589c7115, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_90b35e215ddb314a(__obf_6c08726dd835665f.Start(), PrecedenceBetweenLike)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &BetweenClause{
		Expr:    __obf_59d5298954456b06,
		Between: __obf_5453b4877060f29c,
		AndPos:  __obf_82673cabd01c0c6e,
		And:     __obf_a76aa2b1589c7115,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_67617c797ca4c551(__obf_ec144168e09b07ef Pos) (Expr, error) {
	__obf_cc5f46e872c8b6d2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8b1ee7b41c64fb10(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_23687c623edb8668 *ColumnExprList
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordBy) {
		return __obf_cc5f46e872c8b6d2, nil
	}
	if __obf_23687c623edb8668, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_cb809d4ea5b3fda3(__obf_6c08726dd835665f.Start()); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &LimitByClause{
		Limit:  __obf_cc5f46e872c8b6d2,
		ByExpr: __obf_23687c623edb8668,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_2cbbce4e43fc6a1d(__obf_ec144168e09b07ef Pos) (*WindowFrameClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRows) && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRange) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_9d9d773952ce650a(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_9d9d773952ce650a(__obf_ec144168e09b07ef Pos) (*WindowFrameClause, error) {
	var __obf_51e09f7b8f5be068 string
	if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRows) || __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRange) {
		__obf_51e09f7b8f5be068 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	}

	var __obf_59d5298954456b06 Expr
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordBetween):
		__obf_77a2543f439f6607, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9d9d773952ce650a(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_82673cabd01c0c6e := __obf_6c08726dd835665f.Start()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAnd); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_7deb2e59cd8ec73b, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9d9d773952ce650a(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_59d5298954456b06 = &BetweenClause{
			Between: __obf_77a2543f439f6607,
			AndPos:  __obf_82673cabd01c0c6e,
			And:     __obf_7deb2e59cd8ec73b,
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCurrent):
		__obf_9792a5e8ed70c54c := __obf_6c08726dd835665f.Start()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_4b6b5eda50582cab := __obf_6c08726dd835665f.End()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRow); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_59d5298954456b06 = &WindowFrameCurrentRow{
			CurrentPos: __obf_9792a5e8ed70c54c,
			RowEnd:     __obf_4b6b5eda50582cab,
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordUnbounded):
		__obf_158b530f7b6286ac := __obf_6c08726dd835665f.Start()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

		__obf_426b47dc5caac646 := ""
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPreceding), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFollowing):
			__obf_426b47dc5caac646 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		default:
			return nil, fmt.Errorf("expected PRECEDING or FOLLOWING, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
		__obf_59d5298954456b06 = &WindowFrameUnbounded{
			UnboundedPos: __obf_158b530f7b6286ac,
			Direction:    __obf_426b47dc5caac646,
		}
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt):
		__obf_bbf234a6ecd3f4e8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		var __obf_5ca9c4052a1d3304 Pos
		__obf_426b47dc5caac646 := ""
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPreceding), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFollowing):
			__obf_426b47dc5caac646 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
			__obf_5ca9c4052a1d3304 = __obf_6c08726dd835665f.End()
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		default:
			return nil, fmt.Errorf("expected PRECEDING or FOLLOWING, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
		__obf_59d5298954456b06 = &WindowFrameNumber{
			UnboundedEnd: __obf_5ca9c4052a1d3304,
			Number:       __obf_bbf234a6ecd3f4e8,
			Direction:    __obf_426b47dc5caac646,
		}
	default:
		return nil, fmt.Errorf("expected BETWEEN, CURRENT, UNBOUNDED or integer, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	return &WindowFrameClause{
		FramePos: __obf_ec144168e09b07ef,
		Type:     __obf_51e09f7b8f5be068,
		Extend:   __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_7cb1b9363cd4febf(__obf_ec144168e09b07ef Pos) (*WindowClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWindow) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_b02d59ed4b8ae8cd(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_1f173dd96c037a20(__obf_ec144168e09b07ef Pos) (*WindowExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_632fcc56c9d12081, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_fd55924d3216af0f(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_caf0045a4881ae5b, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_ebb9bc1c3aed994b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bd344b013bd06aca, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2cbbce4e43fc6a1d(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &WindowExpr{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		PartitionBy:   __obf_632fcc56c9d12081,
		OrderBy:       __obf_caf0045a4881ae5b,
		Frame:         __obf_bd344b013bd06aca,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_b02d59ed4b8ae8cd(__obf_ec144168e09b07ef Pos) (*WindowClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordWindow); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_6a5b19ff2fd5fffb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAs); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_93d06e0d10537d84, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1f173dd96c037a20(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &WindowClause{
		WindowPos:  __obf_ec144168e09b07ef,
		Name:       __obf_6a5b19ff2fd5fffb,
		WindowExpr: __obf_93d06e0d10537d84,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_05869b07448040b5(__obf_ec144168e09b07ef Pos) (*ArrayJoinClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLeft) && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordInner) && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordArray) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_8c090c721934d767(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_8c090c721934d767(_ Pos) (*ArrayJoinClause, error) {
	var __obf_9b6cef0a69e574ba string
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLeft), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordInner):
		__obf_9b6cef0a69e574ba = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	}
	__obf_6a3d806ffa5abbc7 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordArray); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordJoin); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &ArrayJoinClause{
		ArrayPos: __obf_6a3d806ffa5abbc7,
		Type:     __obf_9b6cef0a69e574ba,
		Expr:     __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_3fbc0d61ecb35839(__obf_ec144168e09b07ef Pos) (*HavingClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordHaving) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_dcbcb34370c4d8e5(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_dcbcb34370c4d8e5(__obf_ec144168e09b07ef Pos) (*HavingClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordHaving); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9313b53838e90258(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &HavingClause{
		HavingPos: __obf_ec144168e09b07ef,
		Expr:      __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_91dd7b96ab3852e8(_ Pos) (*SubQuery, error) {

	__obf_ccffe79385c42c27 := __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindLParen) != nil

	__obf_38f793cf32eb41c3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_eb6d5fb8ab721753(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_ccffe79385c42c27 {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	return &SubQuery{
		HasParen: __obf_ccffe79385c42c27,
		Select:   __obf_38f793cf32eb41c3,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_eb6d5fb8ab721753(_ Pos) (*SelectQuery, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSelect) && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWith) && !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		return nil, fmt.Errorf("expected SELECT, WITH or (, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}

	__obf_ccffe79385c42c27 := __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindLParen) != nil
	__obf_5958e88998fa645f, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_035ddb37bcf3573c(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordUnion):
		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAll):
			__obf_13aa9bac118eacdc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_eb6d5fb8ab721753(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_5958e88998fa645f.UnionAll = __obf_13aa9bac118eacdc
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDistinct):
			__obf_3d57695c11b584ad, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_035ddb37bcf3573c(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_5958e88998fa645f.UnionDistinct = __obf_3d57695c11b584ad
		default:
			return nil, fmt.Errorf("expected ALL or DISTINCT, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordExcept):
		__obf_7a4697a6c29eb7e5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_035ddb37bcf3573c(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_5958e88998fa645f.Except = __obf_7a4697a6c29eb7e5
	}
	if __obf_ccffe79385c42c27 {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	return __obf_5958e88998fa645f, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_035ddb37bcf3573c(__obf_ec144168e09b07ef Pos) (*SelectQuery, error) { // nolint: funlen
	__obf_44075ecf6324d4d9, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_467482170633e889(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSelect); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	// DISTINCT?
	__obf_ba2025da5b286325 := __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDistinct)

	__obf_9ea55692ea0f33e3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9958c60ea07247a7(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_0f7c8222f0c39543, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_080da970234821e6()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_72000b815a469a34 := __obf_ec144168e09b07ef
	if len(__obf_0f7c8222f0c39543) > 0 {
		__obf_72000b815a469a34 = __obf_0f7c8222f0c39543[len(__obf_0f7c8222f0c39543)-1].End()
	}
	__obf_dfdc05e016af2dee, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f1cb360d4a0dc110(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_dfdc05e016af2dee != nil {
		__obf_72000b815a469a34 = __obf_dfdc05e016af2dee.End()
	}
	__obf_d4630d5c8b26c435, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_05869b07448040b5(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_d4630d5c8b26c435 != nil {
		__obf_72000b815a469a34 = __obf_d4630d5c8b26c435.End()
	}
	__obf_7fc8377cad178732, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4fa84c482d9d2c36(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_7fc8377cad178732 != nil {
		__obf_72000b815a469a34 = __obf_7fc8377cad178732.End()
	}
	__obf_d08062f7e2e50e12, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_644c7856fb96fec9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_d08062f7e2e50e12 != nil {
		__obf_72000b815a469a34 = __obf_d08062f7e2e50e12.End()
	}
	__obf_9eb9c6048386a3ff, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8922a329206ac36e(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_9eb9c6048386a3ff != nil {
		__obf_72000b815a469a34 = __obf_9eb9c6048386a3ff.End()
	}
	__obf_92b3cfb83bec2f84 := false
	__obf_e4929f0b047572c9 := __obf_6c08726dd835665f.Start()
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordWith) {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTotals); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_92b3cfb83bec2f84 = true
		__obf_72000b815a469a34 = __obf_e4929f0b047572c9
	}
	__obf_5215ffc8c9590953, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_3fbc0d61ecb35839(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_5215ffc8c9590953 != nil {
		__obf_72000b815a469a34 = __obf_5215ffc8c9590953.End()
	}
	__obf_474a292c167c5771, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_7cb1b9363cd4febf(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_474a292c167c5771 != nil {
		__obf_72000b815a469a34 = __obf_474a292c167c5771.End()
	}
	__obf_caf0045a4881ae5b, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_ebb9bc1c3aed994b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_caf0045a4881ae5b != nil {
		__obf_72000b815a469a34 = __obf_caf0045a4881ae5b.End()
	}

	var __obf_784e21a2b015d813 *LimitByClause
	var __obf_cc5f46e872c8b6d2 *LimitClause
	__obf_11dda222075ef3fa, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_01637892b214f64f(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_11dda222075ef3fa != nil {
		__obf_72000b815a469a34 = __obf_11dda222075ef3fa.End()
		switch __obf_76a7b9ee242f4947 := __obf_11dda222075ef3fa.(type) {
		case *LimitByClause:
			__obf_784e21a2b015d813 = __obf_76a7b9ee242f4947
			__obf_cc5f46e872c8b6d2, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_733ea0f97d6bb674(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			if __obf_cc5f46e872c8b6d2 != nil {
				__obf_72000b815a469a34 = __obf_cc5f46e872c8b6d2.End()
			}
		case *LimitClause:
			__obf_cc5f46e872c8b6d2 = __obf_76a7b9ee242f4947
		}
	}

	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e7671c889a0d846c(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_de2a52a6d451d493 != nil {
		__obf_72000b815a469a34 = __obf_de2a52a6d451d493.End()
	}

	__obf_b644c4fc62126c43, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8064f1f6302789da(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_b644c4fc62126c43 != nil {
		__obf_72000b815a469a34 = __obf_b644c4fc62126c43.End()
	}

	return &SelectQuery{
		With:         __obf_44075ecf6324d4d9,
		SelectPos:    __obf_ec144168e09b07ef,
		StatementEnd: __obf_72000b815a469a34,
		Top:          __obf_9ea55692ea0f33e3,
		HasDistinct:  __obf_ba2025da5b286325,
		SelectItems:  __obf_0f7c8222f0c39543,
		From:         __obf_dfdc05e016af2dee,
		ArrayJoin:    __obf_d4630d5c8b26c435,
		Window:       __obf_474a292c167c5771,
		Prewhere:     __obf_7fc8377cad178732,
		Where:        __obf_d08062f7e2e50e12,
		GroupBy:      __obf_9eb9c6048386a3ff,
		Having:       __obf_5215ffc8c9590953,
		OrderBy:      __obf_caf0045a4881ae5b,
		LimitBy:      __obf_784e21a2b015d813,
		Limit:        __obf_cc5f46e872c8b6d2,
		Settings:     __obf_de2a52a6d451d493,
		Format:       __obf_b644c4fc62126c43,
		WithTotal:    __obf_92b3cfb83bec2f84,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_4e8a53ed4cbd2d38(__obf_ec144168e09b07ef Pos) (*CTEStmt, error) {
	__obf_d48d0df200f0f844, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_3c6ca65a7cd8f665, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_a2607eef6f61ce1c()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAs); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_38f793cf32eb41c3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &CTEStmt{
		CTEPos:        __obf_ec144168e09b07ef,
		Alias:         __obf_d48d0df200f0f844,
		ColumnAliases: __obf_3c6ca65a7cd8f665,
		Expr:          __obf_38f793cf32eb41c3,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_a2607eef6f61ce1c() ([]*Ident, error) {
	if !__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		return nil, nil
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_c77ba9ec181e23a7 := make([]*Ident, 0)
	for {
		__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_c77ba9ec181e23a7 = append(__obf_c77ba9ec181e23a7, __obf_db617a8291b612d1)
		if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindRParen) {
			break
		}
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindComma); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return __obf_c77ba9ec181e23a7, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_20ef451731c0900a(__obf_ec144168e09b07ef Pos) (*SampleClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSample) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_bdc98acdf333b92a(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_bdc98acdf333b92a(__obf_ec144168e09b07ef Pos) (*SampleClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSample); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1f49cb1871ac781a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c5af6b98cf69daf8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_7dcd4bfa940df213 *RatioExpr
	if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOffset) {
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_7dcd4bfa940df213, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_c5af6b98cf69daf8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	return &SampleClause{
		SamplePos: __obf_ec144168e09b07ef,
		Ratio:     __obf_1f49cb1871ac781a,
		Offset:    __obf_7dcd4bfa940df213,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_316f8b3d471db40c(__obf_ec144168e09b07ef Pos) (*ExplainStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExplain); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_20f1096ce71e2aaa string
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSyntax),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPipeline),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordEstimate),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAst):
		__obf_20f1096ce71e2aaa = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	default:
		return nil, fmt.Errorf("expected SYNTAX, PIPELINE, ESTIMATE or AST, got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	__obf_16a90ef9363b0335, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_eb6d5fb8ab721753(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ExplainStmt{
		ExplainPos: __obf_ec144168e09b07ef,
		Type:       __obf_20f1096ce71e2aaa,
		Statement:  __obf_16a90ef9363b0335,
	}, nil
}
