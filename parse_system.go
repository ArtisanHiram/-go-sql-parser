package __obf_5c48c36c492a1059

import (
	"fmt"
	"strings"
)

func (__obf_6c08726dd835665f *Parser) __obf_fb50e4f94e8494c6(__obf_ec144168e09b07ef Pos) (*SetStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSet); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_22c99aa8880c775f(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &SetStmt{
		SetPos:   __obf_ec144168e09b07ef,
		Settings: __obf_de2a52a6d451d493,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f20a1548b22c7cd3(__obf_ec144168e09b07ef Pos) (*SystemFlushExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFlush); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLogs):
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return &SystemFlushExpr{
			FlushPos:     __obf_ec144168e09b07ef,
			StatementEnd: __obf_8374da3dda57f147.End,
			Logs:         true,
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDistributed):
		__obf_8f61bf7f74613f52, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SystemFlushExpr{
			FlushPos:     __obf_ec144168e09b07ef,
			StatementEnd: __obf_8f61bf7f74613f52.End(),
			Distributed:  __obf_8f61bf7f74613f52,
		}, nil
	default:
		return nil, fmt.Errorf("expected LOGS|DISTRIBUTED")
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_a2d3009d1ea67d85(__obf_ec144168e09b07ef Pos) (*SystemReloadExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReload); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDictionaries):
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return &SystemReloadExpr{
			ReloadPos:    __obf_ec144168e09b07ef,
			StatementEnd: __obf_8374da3dda57f147.End,
			Type:         KeywordDictionaries,
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDictionary):
		__obf_14ba0fcd754281a6, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SystemReloadExpr{
			ReloadPos:    __obf_ec144168e09b07ef,
			StatementEnd: __obf_14ba0fcd754281a6.End(),
			Type:         KeywordDictionary,
			Dictionary:   __obf_14ba0fcd754281a6,
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordEmbedded):
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDictionaries); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SystemReloadExpr{
			ReloadPos:    __obf_ec144168e09b07ef,
			StatementEnd: __obf_8374da3dda57f147.End,
			Type:         "EMBEDDED DICTIONARIES",
		}, nil
	default:
		return nil, fmt.Errorf("expected DICTIONARIES|CONFIG")
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_8606c15c002c0ba9(__obf_ec144168e09b07ef Pos) (*SystemSyncExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSync); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReplica); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_ca11c71eeea3ae19, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &SystemSyncExpr{
		SyncPos: __obf_ec144168e09b07ef,
		Cluster: __obf_ca11c71eeea3ae19,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_d7a9f7046a6756e1(__obf_ec144168e09b07ef Pos) (*SystemCtrlExpr, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordStart) && !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordStop) {
		return nil, fmt.Errorf("expected START|STOP")
	}
	__obf_627d0aaaa03461bb := strings.ToUpper(__obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

	var __obf_9b6cef0a69e574ba string
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDistributed):
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSends):
			__obf_9b6cef0a69e574ba = "DISTRIBUTED SENDS"
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFetches):
			__obf_9b6cef0a69e574ba = "FETCHES"
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordMerges):
			__obf_9b6cef0a69e574ba = "MERGES"
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTtl):
			__obf_9b6cef0a69e574ba = "TTL MERGES"
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordMerges); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
		default:
			return nil, fmt.Errorf("expected SENDS|FETCHES|MERGES|TTL")
		}
		__obf_ca11c71eeea3ae19, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SystemCtrlExpr{
			CtrlPos:      __obf_ec144168e09b07ef,
			StatementEnd: __obf_ca11c71eeea3ae19.End(),
			Command:      __obf_627d0aaaa03461bb,
			Type:         __obf_9b6cef0a69e574ba,
			Cluster:      __obf_ca11c71eeea3ae19,
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordReplicated):
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSends); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_9b6cef0a69e574ba = "REPLICATED SENDS"
		return &SystemCtrlExpr{
			CtrlPos:      __obf_ec144168e09b07ef,
			StatementEnd: __obf_8374da3dda57f147.End,
			Command:      __obf_627d0aaaa03461bb,
			Type:         __obf_9b6cef0a69e574ba,
		}, nil
	default:
		return nil, fmt.Errorf("expected DISTRIBUTED|REPLICATED")
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_61492b5588cbb59f(__obf_ec144168e09b07ef Pos) (*SystemDropExpr, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDrop); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDNS),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordMark),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordUncompressed),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFileSystem),
		__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordQuery):
		__obf_736702d5907b6c61 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCache); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SystemDropExpr{
			DropPos:      __obf_ec144168e09b07ef,
			StatementEnd: __obf_8374da3dda57f147.End,
			Type:         __obf_736702d5907b6c61.String + " CACHE",
		}, nil
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordCompiled):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExpression); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCache); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &SystemDropExpr{
			DropPos:      __obf_ec144168e09b07ef,
			StatementEnd: __obf_8374da3dda57f147.End,
			Type:         "COMPILED EXPRESSION CACHE",
		}, nil
	default:
		return nil, fmt.Errorf("expected DNS|MARK|REPLICA|DATABASE|UNCOMPRESSION|COMPILED|QUERY")
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_93f8e458f3e1893e(__obf_ec144168e09b07ef Pos) (*DeduplicateClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDeduplicate) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_1353fa734d320c38(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_1353fa734d320c38(__obf_ec144168e09b07ef Pos) (*DeduplicateClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDeduplicate); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordBy) {
		return &DeduplicateClause{
			DeduplicatePos: __obf_ec144168e09b07ef,
		}, nil
	}

	__obf_23687c623edb8668, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	var __obf_3205f9d8d6217ff1 *ColumnExprList
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordExcept) {
		__obf_3205f9d8d6217ff1, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	return &DeduplicateClause{
		DeduplicatePos: __obf_ec144168e09b07ef,
		By:             __obf_23687c623edb8668,
		Except:         __obf_3205f9d8d6217ff1,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_0e7142693b38b42a(__obf_ec144168e09b07ef Pos) (*OptimizeStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordOptimize); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_e9254738d691bb46, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_72000b815a469a34 := __obf_e9254738d691bb46.End()

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_5534fedf4db802f7 != nil {
		__obf_72000b815a469a34 = __obf_5534fedf4db802f7.End()
	}

	__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_05e1e036ee3e0a00(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_7c2d28014c13e4d8 != nil {
		__obf_72000b815a469a34 = __obf_7c2d28014c13e4d8.End()
	}

	__obf_f1f990a461a0c267 := false
	__obf_e4929f0b047572c9 := __obf_6c08726dd835665f.Start()
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordFinal) {
		__obf_f1f990a461a0c267 = true
		__obf_72000b815a469a34 = __obf_e4929f0b047572c9
	}

	__obf_37ee18cef9aabde5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_93f8e458f3e1893e(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_37ee18cef9aabde5 != nil {
		__obf_72000b815a469a34 = __obf_37ee18cef9aabde5.End()
	}

	return &OptimizeStmt{
		OptimizePos:  __obf_ec144168e09b07ef,
		StatementEnd: __obf_72000b815a469a34,
		Table:        __obf_e9254738d691bb46,
		OnCluster:    __obf_5534fedf4db802f7,
		Partition:    __obf_7c2d28014c13e4d8,
		HasFinal:     __obf_f1f990a461a0c267,
		Deduplicate:  __obf_37ee18cef9aabde5,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_fb1cc8638b2db0c0(__obf_ec144168e09b07ef Pos) (*SystemStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSystem); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_f9df8023208e8f14 error
	var __obf_59d5298954456b06 Expr
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFlush):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_f20a1548b22c7cd3(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordReload):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_a2d3009d1ea67d85(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSync):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_8606c15c002c0ba9(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordStart), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordStop):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_d7a9f7046a6756e1(__obf_6c08726dd835665f.Start())
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDrop):
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_61492b5588cbb59f(__obf_6c08726dd835665f.Start())
	default:
		return nil, fmt.Errorf("expected FLUSH|RELOAD|SYNC|START|STOP")
	}
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &SystemStmt{
		SystemPos: __obf_ec144168e09b07ef,
		Expr:      __obf_59d5298954456b06,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_9ca3284ee6375174(__obf_ec144168e09b07ef Pos) (*CheckStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCheck); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_e9254738d691bb46, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_05e1e036ee3e0a00(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &CheckStmt{
		CheckPos:  __obf_ec144168e09b07ef,
		Table:     __obf_e9254738d691bb46,
		Partition: __obf_7c2d28014c13e4d8,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_cacac89c20e478b8(_ Pos) (*RoleName, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent):
		__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		var __obf_0d6e1acd3616efc2 *StringLiteral
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindAtSign) != nil {
			__obf_0d6e1acd3616efc2, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
		}
		__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &RoleName{
			Name:      __obf_90fcaf5938886ced,
			Scope:     __obf_0d6e1acd3616efc2,
			OnCluster: __obf_5534fedf4db802f7,
		}, nil
	case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString):
		__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &RoleName{
			Name:      __obf_90fcaf5938886ced,
			OnCluster: __obf_5534fedf4db802f7,
		}, nil
	default:
		return nil, fmt.Errorf("expected <ident> or <string>")
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_e060cb4a9532c503(__obf_ec144168e09b07ef Pos) ([]*RoleSetting, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSettings) {
		return nil, nil
	}
	return __obf_6c08726dd835665f.__obf_d2f73c37f7eaecd4(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_becb80c495082f2e(_ Pos) (*RoleSetting, error) {
	__obf_b183effeb5c2fcbd := make([]*SettingPair, 0)
	for __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) {
		__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		switch __obf_90fcaf5938886ced.Name {
		case "NONE", "READABLE", "WRITABLE", "CONST", "CHANGEABLE_IN_READONLY":
			return &RoleSetting{
				Modifier:     __obf_90fcaf5938886ced,
				SettingPairs: __obf_b183effeb5c2fcbd,
			}, nil
		}
		switch {
		case __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindSingleEQ),
			__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt),
			__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindFloat),
			__obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindString):
			var __obf_3174a0f40b54682f TokenKind
			if __obf_b3c45e8c9bf6beeb := __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindSingleEQ); __obf_b3c45e8c9bf6beeb != nil {
				__obf_3174a0f40b54682f = __obf_b3c45e8c9bf6beeb.Kind
			}
			__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6a5d44fdbc4e11d3(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			// docs: https://clickhouse.com/docs/en/sql-reference/statements/alter/role
			// the operator "=" was required if the variable name is NOT in
			// ["MIN", "MAX", "PROFILE"] and value is existed.
			if __obf_50a706eded5ff2cb != nil && __obf_90fcaf5938886ced.Name != "MIN" && __obf_90fcaf5938886ced.Name != "MAX" && __obf_90fcaf5938886ced.Name != "PROFILE" && __obf_3174a0f40b54682f != TokenKindSingleEQ {
				return nil, fmt.Errorf("expected operator = or no value, but got %s", __obf_3174a0f40b54682f)
			}
			__obf_b183effeb5c2fcbd = append(__obf_b183effeb5c2fcbd, &SettingPair{
				Name:      __obf_90fcaf5938886ced,
				Operation: __obf_3174a0f40b54682f,
				Value:     __obf_50a706eded5ff2cb,
			})
		default:
			__obf_b183effeb5c2fcbd = append(__obf_b183effeb5c2fcbd, &SettingPair{
				Name: __obf_90fcaf5938886ced,
			})
		}

	}
	return &RoleSetting{
		SettingPairs: __obf_b183effeb5c2fcbd,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_d2f73c37f7eaecd4(_ Pos) ([]*RoleSetting, error) {
	__obf_de2a52a6d451d493 := make([]*RoleSetting, 0)
	for {
		__obf_76562e8daa28fdf4, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_becb80c495082f2e(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_de2a52a6d451d493 = append(__obf_de2a52a6d451d493, __obf_76562e8daa28fdf4)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	return __obf_de2a52a6d451d493, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_29d1a0c79db71937(__obf_ec144168e09b07ef Pos) (*CreateRole, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRole); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_2d83786634545e37 := false
	__obf_6fde62b4b102eb28 := false
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIf):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordNot); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExists); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_2d83786634545e37 = true
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOr):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReplace); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_6fde62b4b102eb28 = true
	}

	__obf_5c438f54272f672d := make([]*RoleName, 0)
	__obf_9744913fa50280ce, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_5c438f54272f672d = append(__obf_5c438f54272f672d, __obf_9744913fa50280ce)
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_9744913fa50280ce, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_5c438f54272f672d = append(__obf_5c438f54272f672d, __obf_9744913fa50280ce)
	}
	__obf_72000b815a469a34 := __obf_5c438f54272f672d[len(__obf_5c438f54272f672d)-1].End()

	var __obf_0b9f28db75746ec5 *Ident
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIn) {
		__obf_0b9f28db75746ec5, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_72000b815a469a34 = __obf_0b9f28db75746ec5.__obf_4806eb5085216a49
	}

	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e060cb4a9532c503(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_de2a52a6d451d493 != nil {
		__obf_72000b815a469a34 = __obf_de2a52a6d451d493[len(__obf_de2a52a6d451d493)-1].End()
	}

	return &CreateRole{
		CreatePos:         __obf_ec144168e09b07ef,
		StatementEnd:      __obf_72000b815a469a34,
		IfNotExists:       __obf_2d83786634545e37,
		OrReplace:         __obf_6fde62b4b102eb28,
		RoleNames:         __obf_5c438f54272f672d,
		AccessStorageType: __obf_0b9f28db75746ec5,
		Settings:          __obf_de2a52a6d451d493,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_bf55a3484796ff1f(__obf_ec144168e09b07ef Pos) (*AuthenticationClause, error) {
	__obf_6837bb385cd39356 := &AuthenticationClause{AuthPos: __obf_ec144168e09b07ef}

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNot) {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordIdentified); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_6837bb385cd39356.NotIdentified = true
		__obf_6837bb385cd39356.AuthEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		return __obf_6837bb385cd39356, nil
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordIdentified); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_6837bb385cd39356.AuthEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordWith) {
		if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordLdap) {
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordServer); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_09a6a44dba7f5b2c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_6837bb385cd39356.LdapServer = __obf_09a6a44dba7f5b2c
			__obf_6837bb385cd39356.AuthEnd = __obf_09a6a44dba7f5b2c.End()
		} else if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordKerberos) {
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_6837bb385cd39356.IsKerberos = true
			__obf_6837bb385cd39356.AuthEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
			if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRealm) {
				__obf_8a3e80752ec45f29, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
				if __obf_f9df8023208e8f14 != nil {
					return nil, __obf_f9df8023208e8f14
				}
				__obf_6837bb385cd39356.KerberosRealm = __obf_8a3e80752ec45f29
				__obf_6837bb385cd39356.AuthEnd = __obf_8a3e80752ec45f29.End()
			}
		} else if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) {
			// Auth types like no_password, plaintext_password, etc.
			__obf_f4a7631baeebee32 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_6837bb385cd39356.AuthType = __obf_f4a7631baeebee32
			__obf_6837bb385cd39356.AuthEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End

			if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordBy) {
				__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
				if __obf_f9df8023208e8f14 != nil {
					return nil, __obf_f9df8023208e8f14
				}
				__obf_6837bb385cd39356.AuthValue = __obf_50a706eded5ff2cb
				__obf_6837bb385cd39356.AuthEnd = __obf_50a706eded5ff2cb.End()
			}
		}
	}

	return __obf_6837bb385cd39356, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_6a39aec4eb2f7329(__obf_ec144168e09b07ef Pos) (*HostClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordHost); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0d031212502d7424 := &HostClause{HostPos: __obf_ec144168e09b07ef}

	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordLocal, KeywordAny, KeywordNone):
		__obf_06b6addec282a261 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_0d031212502d7424.HostType = __obf_06b6addec282a261
		__obf_0d031212502d7424.HostEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordName, KeywordRegexp, KeywordIp, KeywordLike):
		__obf_06b6addec282a261 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_0d031212502d7424.HostType = __obf_06b6addec282a261
		__obf_50a706eded5ff2cb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_0d031212502d7424.HostValue = __obf_50a706eded5ff2cb
		__obf_0d031212502d7424.HostEnd = __obf_50a706eded5ff2cb.End()
	default:
		return nil, fmt.Errorf("expected LOCAL|NAME|REGEXP|IP|LIKE|ANY|NONE")
	}

	return __obf_0d031212502d7424, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_76685938f21fe64d(__obf_ec144168e09b07ef Pos) (*DefaultRoleClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDefault); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRole); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_7955ab95300781b9 := &DefaultRoleClause{DefaultPos: __obf_ec144168e09b07ef}

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNone) {
		__obf_7955ab95300781b9.None = true
		__obf_7955ab95300781b9.DefaultEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		return __obf_7955ab95300781b9, nil
	}

	__obf_bba45a1adad0b659 := make([]*RoleName, 0)
	__obf_1d493f6f83812da2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bba45a1adad0b659 = append(__obf_bba45a1adad0b659, __obf_1d493f6f83812da2)

	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_1d493f6f83812da2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_bba45a1adad0b659 = append(__obf_bba45a1adad0b659, __obf_1d493f6f83812da2)
	}

	__obf_7955ab95300781b9.Roles = __obf_bba45a1adad0b659
	__obf_7955ab95300781b9.DefaultEnd = __obf_bba45a1adad0b659[len(__obf_bba45a1adad0b659)-1].End()
	return __obf_7955ab95300781b9, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_09083db275f44061(__obf_ec144168e09b07ef Pos) (*GranteesClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordGrantees); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_30b4c57b58e1cce4 := &GranteesClause{GranteesPos: __obf_ec144168e09b07ef}

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAny) {
		__obf_30b4c57b58e1cce4.Any = true
		__obf_30b4c57b58e1cce4.GranteesEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
	} else if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNone) {
		__obf_30b4c57b58e1cce4.None = true
		__obf_30b4c57b58e1cce4.GranteesEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
	} else {
		// Parse list of grantees
		__obf_1328546616bdb735 := make([]*RoleName, 0)
		__obf_70c7bf2622d282d0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_1328546616bdb735 = append(__obf_1328546616bdb735, __obf_70c7bf2622d282d0)

		for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
			__obf_70c7bf2622d282d0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_1328546616bdb735 = append(__obf_1328546616bdb735, __obf_70c7bf2622d282d0)
		}

		__obf_30b4c57b58e1cce4.Grantees = __obf_1328546616bdb735
		__obf_30b4c57b58e1cce4.GranteesEnd = __obf_1328546616bdb735[len(__obf_1328546616bdb735)-1].End()
	}

	// Check for EXCEPT clause
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordExcept) {
		__obf_22c01a29c5111636 := make([]*RoleName, 0)
		__obf_3205f9d8d6217ff1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_22c01a29c5111636 = append(__obf_22c01a29c5111636, __obf_3205f9d8d6217ff1)

		for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
			__obf_3205f9d8d6217ff1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_22c01a29c5111636 = append(__obf_22c01a29c5111636, __obf_3205f9d8d6217ff1)
		}

		__obf_30b4c57b58e1cce4.ExceptUsers = __obf_22c01a29c5111636
		__obf_30b4c57b58e1cce4.GranteesEnd = __obf_22c01a29c5111636[len(__obf_22c01a29c5111636)-1].End()
	}

	return __obf_30b4c57b58e1cce4, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_33624a024643e014(__obf_25650333a9950c3b *CreateUser) error {
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIf):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordNot); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordExists); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
		__obf_25650333a9950c3b.IfNotExists = true
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordOr):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReplace); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
		__obf_25650333a9950c3b.OrReplace = true
	}
	return nil
}

func (__obf_6c08726dd835665f *Parser) __obf_4ca083596f8af1a5() ([]*RoleName, error) {
	__obf_525ce061e5e48e6e := make([]*RoleName, 0)
	__obf_4046775064f69168, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_525ce061e5e48e6e = append(__obf_525ce061e5e48e6e, __obf_4046775064f69168)

	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_4046775064f69168, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_525ce061e5e48e6e = append(__obf_525ce061e5e48e6e, __obf_4046775064f69168)
	}
	return __obf_525ce061e5e48e6e, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c3984eac70d4d3cc() ([]*HostClause, error) {
	__obf_807398b4816a3e9e := make([]*HostClause, 0)
	__obf_0d031212502d7424, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6a39aec4eb2f7329(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_807398b4816a3e9e = append(__obf_807398b4816a3e9e, __obf_0d031212502d7424)

	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_0d031212502d7424, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6a39aec4eb2f7329(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_807398b4816a3e9e = append(__obf_807398b4816a3e9e, __obf_0d031212502d7424)
	}
	return __obf_807398b4816a3e9e, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_b4b7062b92b0792d(__obf_25650333a9950c3b *CreateUser) (bool, error) {
	__obf_c392d7601d5cd47a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_5dd737481f2df8a6()
	if __obf_f9df8023208e8f14 != nil {
		return false, __obf_f9df8023208e8f14
	}

	switch __obf_c392d7601d5cd47a.String {
	case KeywordRole:
		__obf_7955ab95300781b9, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_76685938f21fe64d(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return false, __obf_f9df8023208e8f14
		}
		__obf_25650333a9950c3b.DefaultRole = __obf_7955ab95300781b9
		__obf_25650333a9950c3b.StatementEnd = __obf_7955ab95300781b9.End()
		return true, nil
	case KeywordDatabase:
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d() // consume DEFAULT
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d() // consume DATABASE
		if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNone) {
			__obf_25650333a9950c3b.DefaultDbNone = true
			__obf_25650333a9950c3b.StatementEnd = __obf_6c08726dd835665f.__obf_558426060b1e63dd().End
		} else {
			__obf_ce3c11fc994ca34d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
			if __obf_f9df8023208e8f14 != nil {
				return false, __obf_f9df8023208e8f14
			}
			__obf_25650333a9950c3b.DefaultDatabase = __obf_ce3c11fc994ca34d
			__obf_25650333a9950c3b.StatementEnd = __obf_ce3c11fc994ca34d.End()
		}
		return true, nil
	}
	return false, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_e4ba4e1fccba031b(__obf_25650333a9950c3b *CreateUser) error {
	__obf_1cd1e8d87e653d57 := true
	for __obf_1cd1e8d87e653d57 {
		switch {
		case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordNot, KeywordIdentified):
			__obf_6837bb385cd39356, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bf55a3484796ff1f(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
			__obf_25650333a9950c3b.Authentication = __obf_6837bb385cd39356
			__obf_25650333a9950c3b.StatementEnd = __obf_6837bb385cd39356.End()

		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordHost):
			__obf_807398b4816a3e9e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c3984eac70d4d3cc()
			if __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
			__obf_25650333a9950c3b.Hosts = __obf_807398b4816a3e9e
			__obf_25650333a9950c3b.StatementEnd = __obf_807398b4816a3e9e[len(__obf_807398b4816a3e9e)-1].End()

		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDefault):
			__obf_b0487c5b9ccc17e1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_b4b7062b92b0792d(__obf_25650333a9950c3b)
			if __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
			if !__obf_b0487c5b9ccc17e1 {
				__obf_1cd1e8d87e653d57 = false
			}

		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordGrantees):
			__obf_30b4c57b58e1cce4, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_09083db275f44061(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
			__obf_25650333a9950c3b.Grantees = __obf_30b4c57b58e1cce4
			__obf_25650333a9950c3b.StatementEnd = __obf_30b4c57b58e1cce4.End()

		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordSettings):
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d() // consume SETTINGS keyword
			__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_d2f73c37f7eaecd4(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
			__obf_25650333a9950c3b.Settings = __obf_de2a52a6d451d493
			if len(__obf_de2a52a6d451d493) > 0 {
				__obf_25650333a9950c3b.StatementEnd = __obf_de2a52a6d451d493[len(__obf_de2a52a6d451d493)-1].End()
			}

		default:
			__obf_1cd1e8d87e653d57 = false
		}
	}
	return nil
}

func (__obf_6c08726dd835665f *Parser) __obf_37c400c93cb313e5(__obf_ec144168e09b07ef Pos) (*CreateUser, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordUser); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_25650333a9950c3b := &CreateUser{CreatePos: __obf_ec144168e09b07ef}

	// Handle IF NOT EXISTS or OR REPLACE
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_33624a024643e014(__obf_25650333a9950c3b); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// Parse user names
	__obf_525ce061e5e48e6e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4ca083596f8af1a5()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_25650333a9950c3b.UserNames = __obf_525ce061e5e48e6e
	__obf_25650333a9950c3b.StatementEnd = __obf_525ce061e5e48e6e[len(__obf_525ce061e5e48e6e)-1].End()

	// Parse optional clauses
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e4ba4e1fccba031b(__obf_25650333a9950c3b); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return __obf_25650333a9950c3b, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_86fba060e071144e(__obf_ec144168e09b07ef Pos) (*DropUserOrRole, error) {
	var __obf_97e11f043db04f10 string
	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordUser, KeywordRole):
		__obf_97e11f043db04f10 = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	default:
		return nil, fmt.Errorf("expected USER|ROLE")
	}

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_2a796b1626aee67d := make([]*RoleName, 0)
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_2a796b1626aee67d = append(__obf_2a796b1626aee67d, __obf_90fcaf5938886ced)
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_2a796b1626aee67d = append(__obf_2a796b1626aee67d, __obf_90fcaf5938886ced)
	}
	__obf_72000b815a469a34 := __obf_2a796b1626aee67d[len(__obf_2a796b1626aee67d)-1].End()

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_5534fedf4db802f7 != nil {
		__obf_72000b815a469a34 = __obf_5534fedf4db802f7.End()
	}

	var __obf_dfdc05e016af2dee *Ident
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordFrom) {
		__obf_dfdc05e016af2dee, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	__obf_6b5b9116b4bb5d66, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_679f1bcc0084c5d8()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &DropUserOrRole{
		DropPos:      __obf_ec144168e09b07ef,
		StatementEnd: __obf_72000b815a469a34,
		Target:       __obf_97e11f043db04f10,
		IfExists:     __obf_0b4347a80f291b2e,
		Names:        __obf_2a796b1626aee67d,
		From:         __obf_dfdc05e016af2dee,
		Modifier:     __obf_6b5b9116b4bb5d66,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_bba9479ef9229008(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

	var __obf_f9df8023208e8f14 error
	var __obf_6ca62ff461e61afc *ParamExprList
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		__obf_6ca62ff461e61afc, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_97a49caaeb662026(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}
	return &PrivilegeClause{
		PrivilegePos: __obf_ec144168e09b07ef,
		Keywords:     []string{__obf_6faea1d9e070bb23},
		Params:       __obf_6ca62ff461e61afc,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_bd03d2d2482c61be(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	__obf_3b8c788c1048ef02 := []string{KeywordAlter}
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIndex):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordIndex)
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordUpdate, KeywordDelete, KeywordUser, KeywordRole, KeywordQuota):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordAdd, KeywordDrop, KeywordModify, KeywordClear, KeywordComment, KeywordRename, KeywordMaterialized):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordColumn):
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordColumn)
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIndex):
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordIndex)
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordConstraint)
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTtl):
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordTtl)
		default:
			return nil, fmt.Errorf("expected COLUMN|INDEX")
		}
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOrder):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordOrder, KeywordBy)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSample):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordSample, KeywordBy)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSettings):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordSettings)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordView):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordView)
		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordModify):
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordModify)
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRefresh):
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordRefresh)
		default:
			return nil, fmt.Errorf("expected MODIFY|REFRESH")
		}
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordMove, KeywordFreeze):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordPartition); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordPartition)
	default:
		return nil, fmt.Errorf("expected UPDATE|DELETE|ADD|DROP|MODIFY|CLEAR|COMMENT|RENAME|MATERIALIZED|ORDER|SAMPLE|SETTINGS|VIEW|MOVE|FREEZE")
	}
	return &PrivilegeClause{
		PrivilegePos: __obf_ec144168e09b07ef,
		Keywords:     __obf_3b8c788c1048ef02,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_3c03a753085c7d3e(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	__obf_3b8c788c1048ef02 := []string{KeywordCreate}
	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordDatabase, KeywordDictionary, KeywordTable, KeywordFunction, KeywordView, KeywordUser, KeywordRole, KeywordQuota):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTemporary):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordTemporary, KeywordTable)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRows):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordPolicy); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordRows, KeywordPolicy)
	default:
		return nil, fmt.Errorf("expected DATABASE|DICTIONARY|TABLE|FUNCTION|VIEW|USER|ROLE|ROWS")
	}
	return &PrivilegeClause{
		PrivilegePos: __obf_ec144168e09b07ef,
		Keywords:     __obf_3b8c788c1048ef02,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_f0156faed176087c(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	__obf_3b8c788c1048ef02 := []string{KeywordDrop}
	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordDatabase, KeywordDictionary, KeywordUser, KeywordRole, KeywordQuota, KeywordTable, KeywordFunction, KeywordView):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
	default:
		return nil, fmt.Errorf("expected DATABASE|DICTIONARY|TABLE|FUNCTION|VIEW")
	}
	return &PrivilegeClause{
		PrivilegePos: __obf_ec144168e09b07ef,
		Keywords:     __obf_3b8c788c1048ef02,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_e2d4616be4e59ac2(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	__obf_3b8c788c1048ef02 := []string{KeywordShow}
	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordDatabases, KeywordDictionaries, KeywordTables, KeywordColumns):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
	default:
		return nil, fmt.Errorf("expected DATABASES|DICTIONARIES|TABLES|COLUMNS")
	}
	return &PrivilegeClause{
		PrivilegePos: __obf_ec144168e09b07ef,
		Keywords:     __obf_3b8c788c1048ef02,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_126771fc3f3bf97f(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	__obf_3b8c788c1048ef02 := []string{KeywordShow}
	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordShutdown, KeywordMerges, KeywordFetches, KeywordSends, KeywordMoves, KeywordCluster):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDrop):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordDrop)
		switch {
		case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCache):
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordCache)
		case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordMark, KeywordDNS, KeywordUncompressed):
			__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
			if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordCache); __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordCache)
		default:
			return nil, fmt.Errorf("expected CACHE|MARK|DNS|UNCOMPRESSED")
		}
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordReload):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordReload)
		switch {
		case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordDictionary, KeywordFunction, KeywordFunctions, KeywordConfig):
			__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
		default:
			return nil, fmt.Errorf("expected DICTIONARY|FUNCTION|FUNCTIONS|CONFIG")
		}
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordFlush):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordFlush)
		switch {
		case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordLogs, KeywordDistributed):
			__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
		default:
			return nil, fmt.Errorf("expected LOGS|DISTRIBUTED")
		}
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTtl):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordTtl)
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordMerges); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordMerges)
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordSync, KeywordRestart):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, __obf_6faea1d9e070bb23)
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReplica); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordReplica)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordReplication):
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordReplication)
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordQueues); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3b8c788c1048ef02 = append(__obf_3b8c788c1048ef02, KeywordQueues)
	default:
		return nil, fmt.Errorf("expected QUEUES|SHUTDOWN|MERGES|FETCHES|SENDS|MOVES|CLUSTER|DROP|RELOAD|FLUSH|TTL|SYNC|RESTART|REPLICATION")
	}
	return &PrivilegeClause{
		PrivilegePos: __obf_ec144168e09b07ef,
		Keywords:     __obf_3b8c788c1048ef02,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_50327af422fb58a9(__obf_ec144168e09b07ef Pos) (*PrivilegeClause, error) {
	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindIdent) {
		if __obf_6c08726dd835665f.__obf_558426060b1e63dd().String == "dictGet" {
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			return &PrivilegeClause{
				PrivilegePos: __obf_ec144168e09b07ef,
				Keywords:     []string{"dictGet"},
			}, nil
		}
	}
	switch {
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordSelect, KeywordInsert):
		return __obf_6c08726dd835665f.__obf_bba9479ef9229008(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAlter):
		return __obf_6c08726dd835665f.__obf_bd03d2d2482c61be(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordCreate):
		return __obf_6c08726dd835665f.__obf_3c03a753085c7d3e(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDrop):
		return __obf_6c08726dd835665f.__obf_f0156faed176087c(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordShow):
		return __obf_6c08726dd835665f.__obf_e2d4616be4e59ac2(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAll), __obf_6c08726dd835665f.__obf_cd8743658787109f(KeywordNone):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return &PrivilegeClause{
			PrivilegePos: __obf_ec144168e09b07ef,
			Keywords:     []string{KeywordAll},
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordKill):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordQuery); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &PrivilegeClause{
			PrivilegePos: __obf_ec144168e09b07ef,
			Keywords:     []string{KeywordKill, KeywordQuery},
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSystem):
		return __obf_6c08726dd835665f.__obf_126771fc3f3bf97f(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAdmin):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordOption); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &PrivilegeClause{
			PrivilegePos: __obf_ec144168e09b07ef,
			Keywords:     []string{KeywordAdmin, KeywordOption},
		}, nil
	case __obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordOptimize, KeywordTruncate):
		__obf_6faea1d9e070bb23 := __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		return &PrivilegeClause{
			PrivilegePos: __obf_ec144168e09b07ef,
			Keywords:     []string{__obf_6faea1d9e070bb23},
		}, nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRole):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAdmin); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &PrivilegeClause{
			PrivilegePos: __obf_ec144168e09b07ef,
			Keywords:     []string{KeywordRole, KeywordAdmin},
		}, nil
	}
	return nil, fmt.Errorf("expected SELECT|INSERT|ALTER|CREATE|DROP|SHOW|KILL|SYSTEM|OPTIMIZE|TRUNCATE")
}

func (__obf_6c08726dd835665f *Parser) __obf_85fa5011224b27f4(_ Pos) ([]*Ident, error) {
	__obf_bba45a1adad0b659 := make([]*Ident, 0)
	__obf_1d493f6f83812da2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_bba45a1adad0b659 = append(__obf_bba45a1adad0b659, __obf_1d493f6f83812da2)
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_1d493f6f83812da2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_bba45a1adad0b659 = append(__obf_bba45a1adad0b659, __obf_1d493f6f83812da2)
	}
	return __obf_bba45a1adad0b659, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_94c5c18fdd53603e(_ Pos) ([]string, error) {
	__obf_3f24e14dec29a69e := make([]string, 0)
	for __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordWith) {
		__obf_254a9a40989ac428, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_d1acea1f0bfc8366(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_3f24e14dec29a69e = append(__obf_3f24e14dec29a69e, __obf_254a9a40989ac428)
	}
	return __obf_3f24e14dec29a69e, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_d1acea1f0bfc8366(_ Pos) (string, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordWith); __obf_f9df8023208e8f14 != nil {
		return "", __obf_f9df8023208e8f14
	}
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return "", __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordOption); __obf_f9df8023208e8f14 != nil {
		return "", __obf_f9df8023208e8f14
	}
	return __obf_db617a8291b612d1.Name, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_8fb5adc62e934004(_ Pos) (*TableIdentifier, error) {
	__obf_db617a8291b612d1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6e47b53bc62fe3df()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindDot) == nil {
		return &TableIdentifier{
			Table: __obf_db617a8291b612d1,
		}, nil
	}
	__obf_1e3d7715afb20d4e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_6e47b53bc62fe3df()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &TableIdentifier{
		Schema: __obf_db617a8291b612d1,
		Table:  __obf_1e3d7715afb20d4e,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_d26dd002f276c848(__obf_ec144168e09b07ef Pos) (*GrantPrivilegeStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordGrant); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	var __obf_93a4a69939dc6f67 []*PrivilegeClause
	__obf_3756ba103416e411, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_50327af422fb58a9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_93a4a69939dc6f67 = append(__obf_93a4a69939dc6f67, __obf_3756ba103416e411)
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_3756ba103416e411, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_50327af422fb58a9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_93a4a69939dc6f67 = append(__obf_93a4a69939dc6f67, __obf_3756ba103416e411)
	}
	__obf_72000b815a469a34 := __obf_93a4a69939dc6f67[len(__obf_93a4a69939dc6f67)-1].End()

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordOn); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_e1229685d78e65e0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8fb5adc62e934004(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTo); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_34d83ce92c1c52b4, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_85fa5011224b27f4(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if len(__obf_34d83ce92c1c52b4) != 0 {
		__obf_72000b815a469a34 = __obf_34d83ce92c1c52b4[len(__obf_34d83ce92c1c52b4)-1].__obf_4806eb5085216a49
	}
	__obf_3f24e14dec29a69e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_94c5c18fdd53603e(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if len(__obf_3f24e14dec29a69e) != 0 {
		__obf_72000b815a469a34 = __obf_6c08726dd835665f.End()
	}

	return &GrantPrivilegeStmt{
		GrantPos:     __obf_ec144168e09b07ef,
		StatementEnd: __obf_72000b815a469a34,
		OnCluster:    __obf_5534fedf4db802f7,
		Privileges:   __obf_93a4a69939dc6f67,
		On:           __obf_e1229685d78e65e0,
		To:           __obf_34d83ce92c1c52b4,
		WithOptions:  __obf_3f24e14dec29a69e,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_7eb287c493060fc0(__obf_ec144168e09b07ef Pos) (*AlterRole, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRole); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_f126a9ac47fd58ef := make([]*RoleRenamePair, 0)
	__obf_4e9a6a9342e80a8c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_b49e79045fee7d4e(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_f126a9ac47fd58ef = append(__obf_f126a9ac47fd58ef, __obf_4e9a6a9342e80a8c)
	for __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) != nil {
		__obf_4e9a6a9342e80a8c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_b49e79045fee7d4e(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_f126a9ac47fd58ef = append(__obf_f126a9ac47fd58ef, __obf_4e9a6a9342e80a8c)
	}
	__obf_72000b815a469a34 := __obf_f126a9ac47fd58ef[len(__obf_f126a9ac47fd58ef)-1].End()

	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e060cb4a9532c503(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_de2a52a6d451d493 != nil {
		__obf_72000b815a469a34 = __obf_de2a52a6d451d493[len(__obf_de2a52a6d451d493)-1].End()
	}

	return &AlterRole{
		AlterPos:        __obf_ec144168e09b07ef,
		StatementEnd:    __obf_72000b815a469a34,
		IfExists:        __obf_0b4347a80f291b2e,
		RoleRenamePairs: __obf_f126a9ac47fd58ef,
		Settings:        __obf_de2a52a6d451d493,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_b49e79045fee7d4e(_ Pos) (*RoleRenamePair, error) {
	__obf_9744913fa50280ce, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_cacac89c20e478b8(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_4e9a6a9342e80a8c := &RoleRenamePair{
		RoleName:     __obf_9744913fa50280ce,
		StatementEnd: __obf_9744913fa50280ce.End(),
	}
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRename) {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTo); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_9123580ee0bb179a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_4e9a6a9342e80a8c.NewName = __obf_9123580ee0bb179a
		__obf_4e9a6a9342e80a8c.StatementEnd = __obf_9123580ee0bb179a.__obf_4806eb5085216a49
	}
	return __obf_4e9a6a9342e80a8c, nil
}
