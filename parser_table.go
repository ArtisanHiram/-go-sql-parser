package __obf_5c48c36c492a1059

import (
	"fmt"
)

func (__obf_6c08726dd835665f *Parser) __obf_c1c5736c785a3197(__obf_ec144168e09b07ef Pos) (DDL, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCreate),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAttach):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_6fde62b4b102eb28 := __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOr, KeywordReplace)
		if __obf_6fde62b4b102eb28 && !__obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordTemporary, KeywordTable, KeywordView, KeywordFunction) {
			return nil, fmt.Errorf("expected keyword: TEMPORARY|TABLE|VIEW|FUNCTION, but got %q", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		}
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDatabase):
			return __obf_6c08726dd835665f.__obf_7e4fdf8cb1435139(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTable),
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTemporary):
			return __obf_6c08726dd835665f.__obf_6aef2684e836c523(__obf_ec144168e09b07ef, __obf_6fde62b4b102eb28)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFunction):
			return __obf_6c08726dd835665f.__obf_ba9332fbc2c668d3(__obf_ec144168e09b07ef, __obf_6fde62b4b102eb28)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordMaterialized):
			return __obf_6c08726dd835665f.__obf_87801ea87e82e5aa(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLive):
			return __obf_6c08726dd835665f.__obf_be88f0282faf574f(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordView):
			return __obf_6c08726dd835665f.__obf_078c9caab0b549b6(__obf_ec144168e09b07ef, __obf_6fde62b4b102eb28)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRole):
			return __obf_6c08726dd835665f.__obf_29d1a0c79db71937(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordUser):
			return __obf_6c08726dd835665f.__obf_37c400c93cb313e5(__obf_ec144168e09b07ef)
		default:
			return nil, fmt.Errorf("expected keyword: DATABASE|TABLE|VIEW|ROLE|USER|FUNCTION|MATERIALIZED, but got %q",
				__obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAlter):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRole):
			return __obf_6c08726dd835665f.__obf_7eb287c493060fc0(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTable):
			return __obf_6c08726dd835665f.__obf_037a485eeb9ef655(__obf_ec144168e09b07ef)
		default:
			return nil, fmt.Errorf("expected keyword: TABLE|ROLE, but got %q", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDrop),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDetach):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDatabase):
			return __obf_6c08726dd835665f.__obf_f38dc18a296c59fe(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTemporary),
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordView),
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDictionary),
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTable):
			return __obf_6c08726dd835665f.__obf_ecfc302f04260e15(__obf_ec144168e09b07ef)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordUser),
			__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRole):
			return __obf_6c08726dd835665f.__obf_86fba060e071144e(__obf_ec144168e09b07ef)
		default:
			return nil, fmt.Errorf("expected keyword: DATABASE|TABLE, but got %q", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTruncate):
		return __obf_6c08726dd835665f.__obf_380eef808c6ad170(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRename):
		return __obf_6c08726dd835665f.__obf_5bb4366bf5cb8b82(__obf_ec144168e09b07ef)
	}
	return nil, nil // nolint
}

func (__obf_6c08726dd835665f *Parser) __obf_649b6c559d681ab5() (string, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRestrict):
		return "RESTRICT", nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCascade):
		return "CASCADE", nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSet, KeywordNull):
		return "SET NULL", nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNo, KeywordAction):
		return "NO ACTION", nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSet, KeywordDefault):
		return "SET DEFAULT", nil
	default:
		return "", fmt.Errorf("unexpected token in reference option: %s", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_7e4fdf8cb1435139(__obf_ec144168e09b07ef Pos) (*CreateDatabase, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDatabase); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// try to parse IF NOT EXISTS clause
	__obf_2d83786634545e37, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	// parse database name
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	StatementEnd := __obf_90fcaf5938886ced.End()
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_5534fedf4db802f7 != nil {
		StatementEnd = __obf_5534fedf4db802f7.End()
	}
	__obf_696e197049bc17f5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_a49541844cace2cf(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_696e197049bc17f5 != nil {
		StatementEnd = __obf_5534fedf4db802f7.End()
	}
	__obf_bd72b7c9d19655ff, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_283dcfe915ae5f8b()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &CreateDatabase{
		CreatePos:    __obf_ec144168e09b07ef,
		StatementEnd: StatementEnd,
		Name:         __obf_90fcaf5938886ced,
		IfNotExists:  __obf_2d83786634545e37,
		OnCluster:    __obf_5534fedf4db802f7,
		Engine:       __obf_696e197049bc17f5,
		Comment:      __obf_bd72b7c9d19655ff,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8eb38045adfc90e4(__obf_ec144168e09b07ef Pos) (*TableOption, error) {
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// some options like DEFAULT CHARSET are written as `DEFAULT CHARSET`
	// so we should consume the second keyword if it exists
	if __obf_90fcaf5938886ced.Name == "DEFAULT" {
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCharset) {
			__obf_90fcaf5938886ced.Name = "DEFAULT CHARSET"
			__obf_90fcaf5938886ced.__obf_4806eb5085216a49 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		}
	}

	__obf_f42d380e9c3da4bd := __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindSingleEQ)
	var __obf_50a706eded5ff2cb Expr

	// If there is an equals sign, or the next token is an identifier (not a keyword that starts another clause),
	// we'll parse it as a value expression.
	if __obf_f42d380e9c3da4bd != nil || __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) {
		var __obf_f9df8023208e8f14 error
		__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_ec144168e09b07ef)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	return &TableOption{
		OptionPos: __obf_ec144168e09b07ef,
		Name:      __obf_90fcaf5938886ced,
		Value:     __obf_50a706eded5ff2cb,
		HasEquals: __obf_f42d380e9c3da4bd != nil,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_6aef2684e836c523(__obf_ec144168e09b07ef Pos, __obf_6fde62b4b102eb28 bool) (*CreateTable, error) {
	__obf_1a1711c4c0b31f67 := &CreateTable{CreatePos: __obf_ec144168e09b07ef, OrReplace: __obf_6fde62b4b102eb28}
	__obf_1a1711c4c0b31f67.HasTemporary = __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTemporary)

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// parse IF NOT EXISTS clause if exists
	var __obf_f9df8023208e8f14 error
	__obf_1a1711c4c0b31f67.IfNotExists, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1a1711c4c0b31f67.Identifier = __obf_14b83a20885153f0

	// try parse UUID clause if exists
	__obf_abf994b6ef65207d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_77397b469e57a5df()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1a1711c4c0b31f67.UUID = __obf_abf994b6ef65207d
	// parse ON CLUSTER clause if exists
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1a1711c4c0b31f67.OnCluster = __obf_5534fedf4db802f7

	__obf_362f223e10be187d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f3cb8727a9f0070b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1a1711c4c0b31f67.TableSchema = __obf_362f223e10be187d

	var __obf_3f24e14dec29a69e []*TableOption
	for {
		// try parse table options, e.g. ENGINE=..., COMMENT=..., etc.
		if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindSemicolon) || __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindEOF) {
			break
		}

		__obf_254a9a40989ac428, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8eb38045adfc90e4(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3f24e14dec29a69e = append(__obf_3f24e14dec29a69e, __obf_254a9a40989ac428)
		__obf_1a1711c4c0b31f67.StatementEnd = __obf_254a9a40989ac428.End()
	}
	__obf_1a1711c4c0b31f67.TableOptions = __obf_3f24e14dec29a69e

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_304d973d6051e40c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_1a1711c4c0b31f67.SubQuery = __obf_304d973d6051e40c
		__obf_1a1711c4c0b31f67.StatementEnd = __obf_304d973d6051e40c.End()
	}
	return __obf_1a1711c4c0b31f67, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_db52c0e877e60ca1(_ Pos) (Expr, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBracket):
		__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_75ce4859121bf521(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &ObjectParams{
			Object: __obf_db617a8291b612d1,
			Params: __obf_6ca62ff461e61afc,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
		__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_801365d47a4491f6 := &FunctionExpr{
			Name:   __obf_db617a8291b612d1,
			Params: __obf_6ca62ff461e61afc,
		}

		__obf_0da3f9e8fe9f553d := __obf_6c08726dd835665f.Start()
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOver) {
			var __obf_74ef00cc7c7c2be8 Expr
			switch {
			case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
				__obf_74ef00cc7c7c2be8, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
			case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
				__obf_74ef00cc7c7c2be8, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_1f173dd96c037a20(__obf_6c08726dd835665f.Start())
				if __obf_f9df8023208e8f14 != nil {
					return nil, __obf_f9df8023208e8f14
				}
			default:
				return nil, fmt.Errorf("expected IDENT or (, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
			}

			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &WindowFunctionExpr{
				Function: __obf_801365d47a4491f6,
				OverPos:  __obf_0da3f9e8fe9f553d,
				OverExpr: __obf_74ef00cc7c7c2be8,
			}, nil
		}
		return __obf_801365d47a4491f6, nil
	case __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindDot) != nil:
		switch {
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
			__obf_477f6b4279b7088e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindDot) != nil {
				__obf_0770976b52fb5c84, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
				if __obf_f9df8023208e8f14 != nil {
					return nil, __obf_f9df8023208e8f14
				}
				return &ColumnIdentifier{
					Schema: __obf_db617a8291b612d1,
					Table:  __obf_477f6b4279b7088e,
					Column: __obf_0770976b52fb5c84,
				}, nil
			}
			return &ColumnIdentifier{
				Table:  __obf_db617a8291b612d1,
				Column: __obf_477f6b4279b7088e,
			}, nil
		case __obf_6c08726dd835665f.__obf_cd8743658787109f("*"):
			__obf_477f6b4279b7088e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f973884475967b90(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &NestedIdentifier{
				Ident:    __obf_db617a8291b612d1,
				DotIdent: __obf_477f6b4279b7088e,
			}, nil
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt):
			__obf_24e20f5c1f551690, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &IndexOperation{
				Object:    __obf_db617a8291b612d1,
				Operation: TokenKindDot,
				Index:     __obf_24e20f5c1f551690,
			}, nil
		default:
			return nil, fmt.Errorf("expected IDENT, NUMBER or *, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
	}
	return __obf_db617a8291b612d1, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_0c6a24c0531f90e9(_ Pos) (*TableIdentifier, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1e3d7715afb20d4e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1791852df6635ee2(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_1e3d7715afb20d4e != nil {
		return &TableIdentifier{
			Schema: __obf_db617a8291b612d1,
			Table:  __obf_1e3d7715afb20d4e,
		}, nil
	}
	return &TableIdentifier{
		Table: __obf_db617a8291b612d1,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f3cb8727a9f0070b(__obf_ec144168e09b07ef Pos) (*SchemaClause, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
		// parse column definitions
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_21d099fed1f769ef, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f5dc09f1c090a072()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SchemaClause{
			__obf_90a4bf0f7d565865: __obf_ec144168e09b07ef,
			__obf_4806eb5085216a49: __obf_bfebc13473c79647,
			Columns:                __obf_21d099fed1f769ef,
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs):
		switch {
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
			__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			switch {
			case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
				// it's a database.table
				__obf_1e3d7715afb20d4e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1791852df6635ee2(__obf_6c08726dd835665f.Start())
				if __obf_f9df8023208e8f14 != nil {
					return nil, __obf_f9df8023208e8f14
				}
				return &SchemaClause{
					__obf_90a4bf0f7d565865: __obf_ec144168e09b07ef,
					__obf_4806eb5085216a49: __obf_1e3d7715afb20d4e.End(),
					AliasTable: &TableIdentifier{
						Schema: __obf_db617a8291b612d1,
						Table:  __obf_1e3d7715afb20d4e,
					},
				}, nil
			case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
				// it's a table function
				__obf_ec7966219608f93c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5260205578d58610(__obf_ec144168e09b07ef)
				if __obf_f9df8023208e8f14 != nil {
					return nil, __obf_f9df8023208e8f14
				}
				return &SchemaClause{
					__obf_90a4bf0f7d565865: __obf_ec144168e09b07ef,
					__obf_4806eb5085216a49: __obf_6c08726dd835665f.End(),
					TableFunction: &TableFunctionExpr{
						Name: __obf_db617a8291b612d1,
						Args: __obf_ec7966219608f93c,
					},
				}, nil
			default:
				return &SchemaClause{
					__obf_90a4bf0f7d565865: __obf_ec144168e09b07ef,
					__obf_4806eb5085216a49: __obf_6c08726dd835665f.End(),
					AliasTable: &TableIdentifier{
						Table: __obf_db617a8291b612d1,
					},
				}, nil
			}
		}
	}
	// no schema is ok for MATERIALIZED VIEW
	return nil, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f5dc09f1c090a072() ([]Expr, error) {
	var __obf_21d099fed1f769ef []Expr
	for {
		var __obf_2cd126e3cfc95891 *Ident
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordConstraint) {
			var __obf_f9df8023208e8f14 error
			__obf_2cd126e3cfc95891, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
		}

		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordPrimary, KeywordKey):
			__obf_736f6a0aaa90e680, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c5e2e211b35c0b2d(__obf_6c08726dd835665f.Start(), "PRIMARY KEY")
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_736f6a0aaa90e680.ConstraintName = __obf_2cd126e3cfc95891
			__obf_21d099fed1f769ef = append(__obf_21d099fed1f769ef, __obf_736f6a0aaa90e680)
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordUnique):
			__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordKey) // consume optional KEY
			__obf_736f6a0aaa90e680, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c5e2e211b35c0b2d(__obf_6c08726dd835665f.Start(), "UNIQUE")
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_736f6a0aaa90e680.ConstraintName = __obf_2cd126e3cfc95891
			__obf_21d099fed1f769ef = append(__obf_21d099fed1f769ef, __obf_736f6a0aaa90e680)
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordForeign):
			__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordKey) // consume optional KEY
			__obf_969d3290d4973af8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_66f7afe7b2a8fbbe(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			if __obf_2cd126e3cfc95891 != nil {
				__obf_969d3290d4973af8.ConstraintName = __obf_2cd126e3cfc95891
			}
			__obf_21d099fed1f769ef = append(__obf_21d099fed1f769ef, __obf_969d3290d4973af8)
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCheck):
			__obf_969d3290d4973af8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dc67ee3f6548209c(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_969d3290d4973af8.ConstraintName = __obf_2cd126e3cfc95891
			__obf_21d099fed1f769ef = append(__obf_21d099fed1f769ef, __obf_969d3290d4973af8)
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIndex):
			__obf_d6c1275a7907851c := __obf_6c08726dd835665f.Start()
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_003f2b4d99fd2201, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_936231be805222ff(__obf_d6c1275a7907851c)
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_21d099fed1f769ef = append(__obf_21d099fed1f769ef, __obf_003f2b4d99fd2201)
		default:
			if __obf_2cd126e3cfc95891 != nil {
				return nil, fmt.Errorf("unexpected CONSTRAINT keyword before column definition")
			}
			// parse column definition
			__obf_45b9c150b55fd597, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2d0ebefc28f6e551(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_21d099fed1f769ef = append(__obf_21d099fed1f769ef, __obf_45b9c150b55fd597)
		}

		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
			continue
		}
		break
	}
	return __obf_21d099fed1f769ef, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_e4dd259ba9b7d3a2() ([]*Ident, error) {
	var __obf_44f8b3009f09d991 []*Ident
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	for {
		__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_44f8b3009f09d991 = append(__obf_44f8b3009f09d991, __obf_db617a8291b612d1)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
			continue
		}
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		break
	}
	return __obf_44f8b3009f09d991, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_dc67ee3f6548209c(__obf_ec144168e09b07ef Pos) (*TableConstraint, error) {
	__obf_969d3290d4973af8 := &TableConstraint{Type: "CHECK", ConstraintPos: __obf_ec144168e09b07ef}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_969d3290d4973af8.CheckExpr = __obf_59d5298954456b06
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_969d3290d4973af8.StatementEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
	return __obf_969d3290d4973af8, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_66f7afe7b2a8fbbe(__obf_ec144168e09b07ef Pos) (*TableConstraint, error) {
	__obf_969d3290d4973af8 := &TableConstraint{Type: "FOREIGN KEY", ConstraintPos: __obf_ec144168e09b07ef}

	// Parse the column list for the foreign key
	__obf_22634606bfe20aef, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e4dd259ba9b7d3a2()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_969d3290d4973af8.Columns = __obf_22634606bfe20aef

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReferences); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_687b7d07f03138b7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_969d3290d4973af8.ReferenceTable = __obf_687b7d07f03138b7

	// Parse the column list for the referenced table
	__obf_17e3a21d0457bb69, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e4dd259ba9b7d3a2()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_969d3290d4973af8.ReferenceColumns = __obf_17e3a21d0457bb69

	for {
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOn, KeywordDelete) {
			__obf_f3d2a63217fbbae6, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_649b6c559d681ab5()
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_969d3290d4973af8.OnDelete = __obf_f3d2a63217fbbae6
		} else if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOn, KeywordUpdate) {
			__obf_f3d2a63217fbbae6, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_649b6c559d681ab5()
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_969d3290d4973af8.OnUpdate = __obf_f3d2a63217fbbae6
		} else {
			break
		}
	}

	return __obf_969d3290d4973af8, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c5e2e211b35c0b2d(__obf_ec144168e09b07ef Pos, __obf_0bfd8f05010ed28e string) (*Key, error) {
	__obf_736f6a0aaa90e680 := &Key{__obf_90a4bf0f7d565865: __obf_ec144168e09b07ef, ConstraintType: __obf_0bfd8f05010ed28e}

	// Try to parse an optional constraint name
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) {
		__obf_2cd126e3cfc95891, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_736f6a0aaa90e680.ConstraintName = __obf_2cd126e3cfc95891
	}

	// parse key columns
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_22634606bfe20aef, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_736f6a0aaa90e680.Columns = __obf_22634606bfe20aef
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_736f6a0aaa90e680.__obf_4806eb5085216a49 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
	return __obf_736f6a0aaa90e680, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_2d0ebefc28f6e551(__obf_ec144168e09b07ef Pos) (*ColumnDef, error) {
	__obf_45b9c150b55fd597 := &ColumnDef{NamePos: __obf_ec144168e09b07ef}

	// parse column name
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_45b9c150b55fd597.Name = __obf_90fcaf5938886ced
	__obf_0f84e313d9897b83 := __obf_90fcaf5938886ced.End()

	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRemove) {
		__obf_525792c9e55240e9, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bfc15a102f6384c3(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_45b9c150b55fd597.Type = __obf_525792c9e55240e9
		__obf_0f84e313d9897b83 = __obf_525792c9e55240e9.End()
	}

	for {
		__obf_b0487c5b9ccc17e1 := true
		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDefault):
			__obf_45b9c150b55fd597.DefaultExpr, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
			__obf_0f84e313d9897b83 = __obf_45b9c150b55fd597.DefaultExpr.End()
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordMaterialized):
			__obf_45b9c150b55fd597.MaterializedExpr, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
			__obf_0f84e313d9897b83 = __obf_45b9c150b55fd597.MaterializedExpr.End()
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAlias):
			__obf_45b9c150b55fd597.AliasExpr, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
			__obf_0f84e313d9897b83 = __obf_45b9c150b55fd597.AliasExpr.End()
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordPrimary, KeywordKey):
			__obf_45b9c150b55fd597.PrimaryKey = true
			__obf_0f84e313d9897b83 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordUnique):
			__obf_45b9c150b55fd597.Unique = true
			__obf_0f84e313d9897b83 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAutoIncrement):
			__obf_45b9c150b55fd597.AutoIncrement = true
			__obf_0f84e313d9897b83 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordNot):
			__obf_5ec3c04d86bc1097 := __obf_6c08726dd835665f.Start()
			__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordNull); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_275573777e0f3e1e := __obf_6c08726dd835665f.__obf_558426060b1e63dd().Pos
			__obf_45b9c150b55fd597.NotNull = &NotNullLiteral{NotPos: __obf_5ec3c04d86bc1097, NullLiteral: &NullLiteral{NullPos: __obf_275573777e0f3e1e}}
			__obf_0f84e313d9897b83 = __obf_275573777e0f3e1e + Pos(len(__obf_6c08726dd835665f.__obf_558426060b1e63dd().String))
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNull):
			__obf_0f84e313d9897b83 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().Pos + Pos(len(__obf_6c08726dd835665f.__obf_558426060b1e63dd().String))
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCodec):
			__obf_45b9c150b55fd597.Codec, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_017aa8e6179c5f09(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_0f84e313d9897b83 = __obf_45b9c150b55fd597.Codec.End()
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTtl):
			__obf_45b9c150b55fd597.TTL, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_1f7bdf3388865ddc(__obf_6c08726dd835665f.Start(), false)
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_0f84e313d9897b83 = __obf_45b9c150b55fd597.TTL.End()
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOn):
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordUpdate); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_801365d47a4491f6, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6eb045e39e101e05(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_45b9c150b55fd597.OnUpdate = __obf_801365d47a4491f6
			__obf_0f84e313d9897b83 = __obf_801365d47a4491f6.End()
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordComment):
			__obf_3bdd004960a2722d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_45b9c150b55fd597.Comment = __obf_3bdd004960a2722d
			__obf_0f84e313d9897b83 = __obf_3bdd004960a2722d.End()
		default:
			__obf_b0487c5b9ccc17e1 = false
		}
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if !__obf_b0487c5b9ccc17e1 {
			break
		}
	}

	__obf_45b9c150b55fd597.ColumnEnd = __obf_0f84e313d9897b83
	return __obf_45b9c150b55fd597, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_7fe586e794b2735c(__obf_ec144168e09b07ef Pos) (Expr, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		switch {
		// nest identifier
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindDot):
			__obf_1e3d7715afb20d4e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1791852df6635ee2(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &NestedIdentifier{
				Ident:    __obf_db617a8291b612d1,
				DotIdent: __obf_1e3d7715afb20d4e,
			}, nil
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
			__obf_ec7966219608f93c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5260205578d58610(__obf_ec144168e09b07ef)
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			return &TableFunctionExpr{
				Name: __obf_db617a8291b612d1,
				Args: __obf_ec7966219608f93c,
			}, nil
		default:
			return __obf_db617a8291b612d1, nil
		}
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
		return __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt), __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordNull):
		return __obf_6c08726dd835665f.__obf_6a5d44fdbc4e11d3(__obf_6c08726dd835665f.Start())
	default:
		return nil, fmt.Errorf("unexpected token: %q, expected <Name>, <literal>", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_5260205578d58610(__obf_ec144168e09b07ef Pos) (*TableArgListExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_8970675111b288ce := make([]Expr, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
		__obf_cb8e9874965fe20f, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_7fe586e794b2735c(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_8970675111b288ce = append(__obf_8970675111b288ce, __obf_cb8e9874965fe20f)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}

	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &TableArgListExpr{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Args:          __obf_8970675111b288ce,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_da3e5916d55d9c7b(__obf_ec144168e09b07ef Pos) (*ClusterClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOn) {
		return nil, nil // nolint
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCluster); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_59d5298954456b06 Expr
	var __obf_f9df8023208e8f14 error
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
	default:
		return nil, fmt.Errorf("unexpected token: %q, expected <IDENT> or <STRING>", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ClusterClause{
		OnPos: __obf_ec144168e09b07ef,
		Expr:  __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_fd55924d3216af0f(__obf_ec144168e09b07ef Pos) (*PartitionByClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordPartition) {
		return nil, nil // nolint
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// parse partition key list
	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cb809d4ea5b3fda3(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &PartitionByClause{
		PartitionPos: __obf_ec144168e09b07ef,
		Expr:         __obf_dbeef39b9d00cf40,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_7e58d63a5ef51fd3(__obf_ec144168e09b07ef Pos) (*PrimaryKeyClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordPrimary) {
		return nil, nil // nolint
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordKey); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// parse partition key list
	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &PrimaryKeyClause{
		PrimaryPos: __obf_ec144168e09b07ef,
		Expr:       __obf_dbeef39b9d00cf40,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ebb9bc1c3aed994b(__obf_ec144168e09b07ef Pos) (*OrderByClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOrder) {
		return nil, nil // nolint
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return __obf_6c08726dd835665f.__obf_7c69417d65042a55(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_7c69417d65042a55(__obf_ec144168e09b07ef Pos) (*OrderByClause, error) {
	__obf_4def69fc554fc0a2 := &OrderByClause{OrderPos: __obf_ec144168e09b07ef, ListEnd: __obf_ec144168e09b07ef}
	__obf_1d87c35fe5483443 := make([]Expr, 0)
	for {
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_58bc99ffbe1f8846(__obf_ec144168e09b07ef)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_59d5298954456b06 == nil {
			break
		}
		__obf_1d87c35fe5483443 = append(__obf_1d87c35fe5483443, __obf_59d5298954456b06)

		if __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() || __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	if len(__obf_1d87c35fe5483443) > 0 {
		__obf_4def69fc554fc0a2.ListEnd = __obf_1d87c35fe5483443[len(__obf_1d87c35fe5483443)-1].End()
	}
	__obf_4def69fc554fc0a2.Items = __obf_1d87c35fe5483443
	return __obf_4def69fc554fc0a2, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_58bc99ffbe1f8846(__obf_ec144168e09b07ef Pos) (*OrderExpr, error) {
	// parse column expr
	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_d48d0df200f0f844 *Ident
	if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAs) {
		// It should be a subquery instead of an order by alias if the `AS` is followed by `SELECT` keyword.
		if __obf_c392d7601d5cd47a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6(); __obf_f9df8023208e8f14 == nil && __obf_c392d7601d5cd47a.ToString() == KeywordSelect {
			return &OrderExpr{
				OrderPos: __obf_ec144168e09b07ef,
				Expr:     __obf_dbeef39b9d00cf40,
			}, nil
		}
		// consume the `AS` keyword
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_d48d0df200f0f844, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	} else if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTtl) {
		return &OrderExpr{
			OrderPos: __obf_ec144168e09b07ef,
			Expr:     __obf_dbeef39b9d00cf40,
		}, nil
	}

	__obf_426b47dc5caac646 := OrderDirectionNone
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAsc), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAscending):
		__obf_426b47dc5caac646 = OrderDirectionAsc
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDesc), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDescending):
		__obf_426b47dc5caac646 = OrderDirectionDesc
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	}
	return &OrderExpr{
		OrderPos:  __obf_ec144168e09b07ef,
		Alias:     __obf_d48d0df200f0f844,
		Expr:      __obf_dbeef39b9d00cf40,
		Direction: __obf_426b47dc5caac646,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_1f7bdf3388865ddc(__obf_ec144168e09b07ef Pos, __obf_26134eebb69383e7 bool) (*TTLClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTtl) {
		return nil, nil // nolint
	}
	__obf_900d941faadc27e6 := &TTLClause{TTLPos: __obf_ec144168e09b07ef, ListEnd: __obf_ec144168e09b07ef}
	// accept the TTL keyword
	__obf_1d87c35fe5483443, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_12776640ba12b00a(__obf_ec144168e09b07ef, __obf_26134eebb69383e7)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if len(__obf_1d87c35fe5483443) > 0 {
		__obf_900d941faadc27e6.ListEnd = __obf_1d87c35fe5483443[len(__obf_1d87c35fe5483443)-1].End()
	}
	__obf_900d941faadc27e6.Items = __obf_1d87c35fe5483443
	return __obf_900d941faadc27e6, nil
}

// parseTTLClause parses the TTL clause.
// allowMultiValues is used to determine whether to allow multiple TTL values.
func (__obf_6c08726dd835665f *Parser) __obf_12776640ba12b00a(__obf_ec144168e09b07ef Pos, __obf_26134eebb69383e7 bool) ([]*TTLExpr, error) {
	__obf_1d87c35fe5483443 := make([]*TTLExpr, 0)
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bb903a211c0fb2aa(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1d87c35fe5483443 = append(__obf_1d87c35fe5483443, __obf_59d5298954456b06)
	for __obf_26134eebb69383e7 && !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bb903a211c0fb2aa(__obf_ec144168e09b07ef)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_1d87c35fe5483443 = append(__obf_1d87c35fe5483443, __obf_59d5298954456b06)
	}
	return __obf_1d87c35fe5483443, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_703a923ae9a82538(__obf_ec144168e09b07ef Pos) (*TTLPolicy, error) {
	var __obf_cea981c857185061 *TTLPolicyRule
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTo):
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDisk) {
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_cea981c857185061 = &TTLPolicyRule{RulePos: __obf_ec144168e09b07ef, ToDisk: __obf_50a706eded5ff2cb}
		} else if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordVolume) {
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_cea981c857185061 = &TTLPolicyRule{RulePos: __obf_ec144168e09b07ef, ToVolume: __obf_50a706eded5ff2cb}
		} else {
			return nil, fmt.Errorf("unexpected token: %q, expected DISK or VOLUME", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDelete), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRecompress):
		__obf_b3c45e8c9bf6beeb := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_f2235667f9d2d560 := &TTLPolicyRuleAction{
			ActionPos: __obf_b3c45e8c9bf6beeb.Pos,
			ActionEnd: __obf_b3c45e8c9bf6beeb.End,
			Action:    __obf_b3c45e8c9bf6beeb.ToString(),
		}
		__obf_a6c09a48a67146f3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_017aa8e6179c5f09(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_f2235667f9d2d560.Codec = __obf_a6c09a48a67146f3
		__obf_cea981c857185061 = &TTLPolicyRule{RulePos: __obf_ec144168e09b07ef, Action: __obf_f2235667f9d2d560}
	default:
		return nil, nil // nolint
	}
	__obf_9a744295b5154a22 := &TTLPolicy{Item: __obf_cea981c857185061}

	__obf_d08062f7e2e50e12, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_644c7856fb96fec9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_9a744295b5154a22.Where = __obf_d08062f7e2e50e12

	__obf_9eb9c6048386a3ff, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8922a329206ac36e(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_9a744295b5154a22.GroupBy = __obf_9eb9c6048386a3ff
	return __obf_9a744295b5154a22, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_bb903a211c0fb2aa(__obf_ec144168e09b07ef Pos) (*TTLExpr, error) {
	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_9a744295b5154a22, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_703a923ae9a82538(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &TTLExpr{
		TTLPos: __obf_ec144168e09b07ef,
		Expr:   __obf_dbeef39b9d00cf40,
		Policy: __obf_9a744295b5154a22,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_b7545593fd5c4044(__obf_ec144168e09b07ef Pos) (*SampleByClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSample) {
		return nil, nil // nolint
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// parse sample by expr
	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &SampleByClause{
		SamplePos: __obf_ec144168e09b07ef,
		Expr:      __obf_dbeef39b9d00cf40,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_e7671c889a0d846c(__obf_ec144168e09b07ef Pos) (*SettingsClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSettings) {
		return nil, nil // nolint
	}
	return __obf_6c08726dd835665f.__obf_22c99aa8880c775f(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_22c99aa8880c775f(__obf_ec144168e09b07ef Pos) (*SettingsClause, error) {
	__obf_de2a52a6d451d493 := &SettingsClause{SettingsPos: __obf_ec144168e09b07ef, ListEnd: __obf_ec144168e09b07ef}
	__obf_1d87c35fe5483443 := make([]*SettingExprList, 0)
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_d95c706985715076(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_1d87c35fe5483443 = append(__obf_1d87c35fe5483443, __obf_59d5298954456b06)
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_d95c706985715076(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_1d87c35fe5483443 = append(__obf_1d87c35fe5483443, __obf_59d5298954456b06)
	}
	if len(__obf_1d87c35fe5483443) > 0 {
		__obf_de2a52a6d451d493.ListEnd = __obf_1d87c35fe5483443[len(__obf_1d87c35fe5483443)-1].End()
	}
	__obf_de2a52a6d451d493.Items = __obf_1d87c35fe5483443
	return __obf_de2a52a6d451d493, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_d95c706985715076(__obf_ec144168e09b07ef Pos) (*SettingExprList, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindSingleEQ); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_59d5298954456b06 Expr
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt):
		__obf_bbf234a6ecd3f4e8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be6d7010cf6942c1(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_59d5298954456b06 = __obf_bbf234a6ecd3f4e8
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString):
		__obf_ff4fce983cc23596, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
		__obf_59d5298954456b06 = __obf_ff4fce983cc23596
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBrace):
		__obf_262e7b6fc564b6bc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9bd54ca82692a592(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_59d5298954456b06 = __obf_262e7b6fc564b6bc
	default:
		return nil, fmt.Errorf("unexpected token: %q, expected <number> or <string>", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}

	return &SettingExprList{
		SettingsPos: __obf_ec144168e09b07ef,
		Name:        __obf_db617a8291b612d1,
		Expr:        __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_67d31fcfc5d9ec57(__obf_ec144168e09b07ef Pos) (*DestinationClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTo); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &DestinationClause{
		ToPos:           __obf_ec144168e09b07ef,
		TableIdentifier: __obf_14b83a20885153f0,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_a49541844cace2cf(__obf_ec144168e09b07ef Pos) (*EngineExpr, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordEngine) {
		return nil, nil // nolint
	}
	return __obf_6c08726dd835665f.__obf_fa2bd4d7e20a7c01(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_fa2bd4d7e20a7c01(__obf_ec144168e09b07ef Pos) (*EngineExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordEngine); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	_ = __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindSingleEQ)

	__obf_696e197049bc17f5 := &EngineExpr{EnginePos: __obf_ec144168e09b07ef}
	var __obf_c8eb7ff26cbd20bd Pos
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_696e197049bc17f5.Name = __obf_db617a8291b612d1.Name
		__obf_c8eb7ff26cbd20bd = __obf_db617a8291b612d1.End()
		if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
			__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.Params = __obf_6ca62ff461e61afc
			__obf_696e197049bc17f5.EngineEnd = __obf_6ca62ff461e61afc.End()
		}
	default:
		return nil, fmt.Errorf("unexpected token: %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}

	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOrder):
			__obf_caf0045a4881ae5b, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_ebb9bc1c3aed994b(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.OrderBy = __obf_caf0045a4881ae5b
			__obf_c8eb7ff26cbd20bd = __obf_caf0045a4881ae5b.End()
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPartition):
			__obf_632fcc56c9d12081, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_fd55924d3216af0f(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.PartitionBy = __obf_632fcc56c9d12081
			__obf_c8eb7ff26cbd20bd = __obf_632fcc56c9d12081.End()
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPrimary):
			__obf_08558cf6eb22cab3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_7e58d63a5ef51fd3(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.PrimaryKey = __obf_08558cf6eb22cab3
			__obf_c8eb7ff26cbd20bd = __obf_08558cf6eb22cab3.End()
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSample):
			__obf_5eb9504199ce4362, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_b7545593fd5c4044(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.SampleBy = __obf_5eb9504199ce4362
			__obf_c8eb7ff26cbd20bd = __obf_5eb9504199ce4362.End()
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTtl):
			__obf_2b8f34f8c6e81a8a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_1f7bdf3388865ddc(__obf_6c08726dd835665f.Start(), true)
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.TTL = __obf_2b8f34f8c6e81a8a
			__obf_c8eb7ff26cbd20bd = __obf_2b8f34f8c6e81a8a.End()
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSettings):
			__obf_63c26b049615419d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e7671c889a0d846c(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_696e197049bc17f5.Settings = __obf_63c26b049615419d
			__obf_c8eb7ff26cbd20bd = __obf_63c26b049615419d.End()
		default:
			__obf_696e197049bc17f5.EngineEnd = __obf_c8eb7ff26cbd20bd
			return __obf_696e197049bc17f5, nil
		}
	}
	__obf_696e197049bc17f5.EngineEnd = __obf_c8eb7ff26cbd20bd
	return __obf_696e197049bc17f5, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_46397e2293dd9abf(__obf_ec144168e09b07ef Pos) (Expr, error) {
	var __obf_f9df8023208e8f14 error
	var __obf_59d5298954456b06 Expr
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCreate),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAttach),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAlter),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDrop),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDetach),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTruncate),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRename):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_c1c5736c785a3197(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSelect), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWith):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_eb6d5fb8ab721753(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDelete):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_fcab625d503197de(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordInsert):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_6c4fbb135629677c(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordUse):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_60c982c5251197b0(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSet):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_fb50e4f94e8494c6(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSystem):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_fb1cc8638b2db0c0(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOptimize):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_0e7142693b38b42a(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCheck):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_9ca3284ee6375174(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordExplain):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_316f8b3d471db40c(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordGrant):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_d26dd002f276c848(__obf_ec144168e09b07ef)
	default:
		return nil, fmt.Errorf("unexpected token: %q", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	_, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_8064f1f6302789da(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// Statement can be terminated by ';' or EOF
	if __obf_6c08726dd835665f.__obf_558426060b1e63dd() != nil && !__obf_6c08726dd835665f.__obf_cd8743658787109f(";") {
		return nil, fmt.Errorf("<EOF> or ';' was expected, but got: %q", __obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}
	return __obf_59d5298954456b06, nil
}

func (__obf_6c08726dd835665f *Parser) Parse() ([]Expr, error) {
	var __obf_e031cea0edc96265 []Expr
	for {
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
			break
		}
		if __obf_6c08726dd835665f.__obf_cd8743658787109f(";") {
			continue
		}
		__obf_16a90ef9363b0335, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_46397e2293dd9abf(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_6c08726dd835665f.__obf_5c3f2daaca0d7b82(__obf_f9df8023208e8f14)
		}
		__obf_e031cea0edc96265 = append(__obf_e031cea0edc96265, __obf_16a90ef9363b0335)
	}
	return __obf_e031cea0edc96265, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_60c982c5251197b0(__obf_ec144168e09b07ef Pos) (*UseStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordUse); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_12a6e7c8b773ff93, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &UseStmt{
		UsePos:       __obf_ec144168e09b07ef,
		Database:     __obf_12a6e7c8b773ff93,
		StatementEnd: __obf_12a6e7c8b773ff93.End(),
	}, nil
}

// syntax: TRUNCATE TEMPORARY? TABLE (IF EXISTS)? tableIdentifier clusterClause?;
func (__obf_6c08726dd835665f *Parser) __obf_380eef808c6ad170(__obf_ec144168e09b07ef Pos) (*TruncateTable, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTruncate); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_9edfdbf217bdc22c := __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTemporary)

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0f8b3d6295df223c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_67a1e5fdada6f74c := &TruncateTable{
		TruncatePos:  __obf_ec144168e09b07ef,
		IsTemporary:  __obf_9edfdbf217bdc22c,
		IfExists:     __obf_0b4347a80f291b2e,
		Name:         __obf_0f8b3d6295df223c,
		OnCluster:    __obf_5534fedf4db802f7,
		StatementEnd: __obf_0f8b3d6295df223c.End(),
	}

	if __obf_5534fedf4db802f7 != nil {
		__obf_67a1e5fdada6f74c.StatementEnd = __obf_5534fedf4db802f7.End()
	}

	return __obf_67a1e5fdada6f74c, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_fcab625d503197de(__obf_ec144168e09b07ef Pos) (*DeleteClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDelete); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFrom); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordWhere); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_8dab73877b48acec, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &DeleteClause{
		DeletePos: __obf_ec144168e09b07ef,
		Table:     __obf_14b83a20885153f0,
		OnCluster: __obf_5534fedf4db802f7,
		WhereExpr: __obf_8dab73877b48acec,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ad16b7a8bfe6c063(__obf_ec144168e09b07ef Pos) (*ColumnNamesExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_9b3921fff169289e []NestedIdentifier
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindRParen) == nil {
		__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}

		__obf_9b3921fff169289e = append(__obf_9b3921fff169289e, *__obf_90fcaf5938886ced)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ColumnNamesExpr{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		ColumnNames:   __obf_9b3921fff169289e,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c160eb054c2ee859(__obf_ec144168e09b07ef Pos) (Expr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLBrace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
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

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRBrace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &TypedPlaceholder{
		LeftBracePos:  __obf_ec144168e09b07ef,
		RightBracePos: __obf_6c08726dd835665f.Start(),
		Name:          __obf_90fcaf5938886ced,
		Type:          __obf_525792c9e55240e9,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c2ad843b732832f1(__obf_ec144168e09b07ef Pos) (*AssignmentValues, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_50a706eded5ff2cb Expr
	var __obf_f9df8023208e8f14 error
	__obf_6be7e7c80287b7ad := make([]Expr, 0)
	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() && __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindRParen) == nil {
		switch {
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen):
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_c2ad843b732832f1(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLBrace):
			// placeholder with type, e.g. {a :Int32}, {b :DateTime(6)}
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_c160eb054c2ee859(__obf_6c08726dd835665f.Start())
		default:
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		}
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_6be7e7c80287b7ad = append(__obf_6be7e7c80287b7ad, __obf_50a706eded5ff2cb)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	__obf_bfebc13473c79647 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &AssignmentValues{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_bfebc13473c79647,
		Values:        __obf_6be7e7c80287b7ad,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_6c4fbb135629677c(__obf_ec144168e09b07ef Pos) (*InsertStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordInsert); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordInto); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_08615459c92dc93d := &InsertStmt{InsertPos: __obf_ec144168e09b07ef}
	__obf_08615459c92dc93d.HasTableKeyword = __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTable)

	var __obf_e9254738d691bb46 Expr
	var __obf_f9df8023208e8f14 error
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordFunction) {
		__obf_e9254738d691bb46, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_6eb045e39e101e05(__obf_6c08726dd835665f.Start())
	} else {
		__obf_e9254738d691bb46, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_08615459c92dc93d.Table = __obf_e9254738d691bb46

	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		// parse column names
		__obf_08615459c92dc93d.ColumnNames, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_ad16b7a8bfe6c063(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFormat):
		__obf_08615459c92dc93d.Format, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_6c4d07d1b2af80a1(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordValues):
		// consume VALUES keyword
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_6be7e7c80287b7ad := make([]*AssignmentValues, 0)
		for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c2ad843b732832f1(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_6be7e7c80287b7ad = append(__obf_6be7e7c80287b7ad, __obf_50a706eded5ff2cb)
			if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
				break
			}
		}
		__obf_08615459c92dc93d.Values = __obf_6be7e7c80287b7ad
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSelect):
		__obf_08615459c92dc93d.SelectExpr, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_eb6d5fb8ab721753(__obf_6c08726dd835665f.Start())
	default:
		// do nothing
	}

	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return __obf_08615459c92dc93d, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_5bb4366bf5cb8b82(__obf_ec144168e09b07ef Pos) (*RenameStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRename); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_313d37f78a60a6a1 := KeywordTable
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDictionary):
		__obf_313d37f78a60a6a1 = KeywordDictionary
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDatabase):
		__obf_313d37f78a60a6a1 = KeywordDatabase
	default:
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	__obf_b41bb99253343614, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5022c991bf6f88d8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_ed07febf4a1d3c1b := []*TargetPair{__obf_b41bb99253343614}
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_004737335cb6855c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5022c991bf6f88d8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_ed07febf4a1d3c1b = append(__obf_ed07febf4a1d3c1b, __obf_004737335cb6855c)
	}

	__obf_1f9ce2520286ee52 := &RenameStmt{
		RenamePos:    __obf_ec144168e09b07ef,
		StatementEnd: __obf_ed07febf4a1d3c1b[len(__obf_ed07febf4a1d3c1b)-1].End(),

		RenameTarget:   __obf_313d37f78a60a6a1,
		TargetPairList: __obf_ed07febf4a1d3c1b,
	}

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_5534fedf4db802f7 != nil {
		__obf_1f9ce2520286ee52.OnCluster = __obf_5534fedf4db802f7
		__obf_1f9ce2520286ee52.StatementEnd = __obf_5534fedf4db802f7.End()
	}

	return __obf_1f9ce2520286ee52, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_5022c991bf6f88d8(_ Pos) (*TargetPair, error) {
	__obf_e4e86bb26ae89390, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTo); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_fead39cf259fdf24, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &TargetPair{
		Old: __obf_e4e86bb26ae89390,
		New: __obf_fead39cf259fdf24,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ba9332fbc2c668d3(__obf_ec144168e09b07ef Pos, __obf_6fde62b4b102eb28 bool) (*CreateFunction, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFunction); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_2d83786634545e37, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_15cc5f493b9bf8e9, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAs); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindArrow); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &CreateFunction{
		CreatePos:    __obf_ec144168e09b07ef,
		OrReplace:    __obf_6fde62b4b102eb28,
		IfNotExists:  __obf_2d83786634545e37,
		FunctionName: __obf_15cc5f493b9bf8e9,
		OnCluster:    __obf_5534fedf4db802f7,
		Params:       __obf_6ca62ff461e61afc,
		Expr:         __obf_59d5298954456b06,
	}, nil
}
