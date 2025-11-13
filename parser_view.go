package __obf_5c48c36c492a1059

import "fmt"

// parseCreateMaterializedView parses a CREATE MATERIALIZED VIEW statement.
//
// The syntax is as follows:
// CREATE MATERIALIZED VIEW [IF NOT EXISTS] [db.]table_name [ON CLUSTER cluster]
// REFRESH EVERY|AFTER interval [OFFSET interval]
// [RANDOMIZE FOR interval]
// [DEPENDS ON [db.]name [, [db.]name [, ...]]]
// [SETTINGS name = value [, name = value [, ...]]]
// [APPEND]
// [TO[db.]name] [(columns)] [ENGINE = engine]
// [EMPTY]
// [DEFINER = { user | CURRENT_USER }] [SQL SECURITY { DEFINER | NONE }]
// AS SELECT ...
// [COMMENT 'comment']
func (__obf_6c08726dd835665f *Parser) __obf_87801ea87e82e5aa(__obf_ec144168e09b07ef Pos) (*CreateMaterializedView, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordMaterialized); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordView); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_aa924cc2db1c4c58 := &CreateMaterializedView{CreatePos: __obf_ec144168e09b07ef}

	// parse IF NOT EXISTS clause if exists
	var __obf_f9df8023208e8f14 error
	__obf_aa924cc2db1c4c58.IfNotExists, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_aa924cc2db1c4c58.Name = __obf_14b83a20885153f0

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_aa924cc2db1c4c58.OnCluster = __obf_5534fedf4db802f7

	__obf_6f9bb60d96191e36, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c95f3def71190e2(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_aa924cc2db1c4c58.Refresh = __obf_6f9bb60d96191e36

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRandomize, KeywordFor) {
		__obf_376122253cbd4411, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_93ce380cba8e0cf6(false)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_aa924cc2db1c4c58.RandomizeFor = __obf_376122253cbd4411
	}
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDepends, KeywordOn) {
		__obf_6a50bbd051f975dd := make([]*TableIdentifier, 0)
		__obf_e9254738d691bb46, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_6a50bbd051f975dd = append(__obf_6a50bbd051f975dd, __obf_e9254738d691bb46)
		for __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindComma) {
			__obf_e9254738d691bb46, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_6a50bbd051f975dd = append(__obf_6a50bbd051f975dd, __obf_e9254738d691bb46)
		}
		__obf_aa924cc2db1c4c58.DependsOn = __obf_6a50bbd051f975dd
	}
	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e7671c889a0d846c(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_aa924cc2db1c4c58.Settings = __obf_de2a52a6d451d493
	__obf_aa924cc2db1c4c58.HasAppend = __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAppend)

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTo):
		__obf_654c1c77295a283a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_67d31fcfc5d9ec57(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_aa924cc2db1c4c58.Destination = __obf_654c1c77295a283a
		__obf_aa924cc2db1c4c58.StatementEnd = __obf_654c1c77295a283a.End()
		if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
			__obf_362f223e10be187d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f3cb8727a9f0070b(__obf_6c08726dd835665f.Start())
			if __obf_f9df8023208e8f14 != nil {
				return nil, __obf_f9df8023208e8f14
			}
			__obf_aa924cc2db1c4c58.Destination.TableSchema = __obf_362f223e10be187d
		}
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordEngine):
		__obf_696e197049bc17f5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_fa2bd4d7e20a7c01(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_aa924cc2db1c4c58.Engine = __obf_696e197049bc17f5
		__obf_aa924cc2db1c4c58.StatementEnd = __obf_696e197049bc17f5.End()
	default:
		return nil, fmt.Errorf("unexpected token: %q, expected TO or ENGINE", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	__obf_aa924cc2db1c4c58.HasEmpty = __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordEmpty)

	// Parse DEFINER clause
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDefiner) {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindSingleEQ); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_7067864643d454d2, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_aa924cc2db1c4c58.Definer = __obf_7067864643d454d2
	}

	// Parse SQL SECURITY clause
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSQL, KeywordSecurity) {
		if !__obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordDefiner, KeywordNone) {
			return nil, fmt.Errorf("expected DEFINER or NONE after SQL SECURITY, got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
		}
		__obf_aa924cc2db1c4c58.SQLSecurity = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
	}

	// Check for POPULATE before AS SELECT - only valid with ENGINE and no Destination
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordPopulate) {
		if __obf_aa924cc2db1c4c58.Destination != nil {
			return nil, fmt.Errorf("POPULATE is only allowed when using ENGINE, not with TO clause")
		}
		if __obf_aa924cc2db1c4c58.Engine == nil {
			return nil, fmt.Errorf("POPULATE requires ENGINE to be specified")
		}
		__obf_aa924cc2db1c4c58.Populate = true
		__obf_aa924cc2db1c4c58.StatementEnd = __obf_6c08726dd835665f.Start()
	}

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_304d973d6051e40c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_aa924cc2db1c4c58.SubQuery = __obf_304d973d6051e40c
		__obf_aa924cc2db1c4c58.StatementEnd = __obf_304d973d6051e40c.End()
	}

	__obf_3bdd004960a2722d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_283dcfe915ae5f8b()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_aa924cc2db1c4c58.Comment = __obf_3bdd004960a2722d
	return __obf_aa924cc2db1c4c58, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_0c95f3def71190e2(__obf_ec144168e09b07ef Pos) (*RefreshExpr, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordRefresh) {
		return nil, nil // nolint
	}

	// REFRESH EVERY|AFTER interval
	__obf_6f9bb60d96191e36 := &RefreshExpr{RefreshPos: __obf_ec144168e09b07ef}
	if !__obf_6c08726dd835665f.__obf_cc15982b0e0ac834(KeywordEvery, KeywordAfter) {
		return nil, fmt.Errorf("expected EVERY or AFTER, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	__obf_6f9bb60d96191e36.Frequency = __obf_6c08726dd835665f.__obf_558426060b1e63dd().String
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

	__obf_68f58f9569822f14, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_93ce380cba8e0cf6(false)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_6f9bb60d96191e36.Interval = __obf_68f58f9569822f14

	// [OFFSET interval]
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordOffset) {
		__obf_7dcd4bfa940df213, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_93ce380cba8e0cf6(false)
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_6f9bb60d96191e36.Offset = __obf_7dcd4bfa940df213
	}

	return __obf_6f9bb60d96191e36, nil
}

// (ATTACH | CREATE) (OR REPLACE)? VIEW (IF NOT EXISTS)? tableIdentifier uuidClause? clusterClause? tableSchemaClause? subqueryClause
func (__obf_6c08726dd835665f *Parser) __obf_078c9caab0b549b6(__obf_ec144168e09b07ef Pos, __obf_6fde62b4b102eb28 bool) (*CreateView, error) {
	__obf_4bd755ce294a373e := &CreateView{CreatePos: __obf_ec144168e09b07ef, OrReplace: __obf_6fde62b4b102eb28}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordView); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_f9df8023208e8f14 error
	__obf_4bd755ce294a373e.IfNotExists, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_4bd755ce294a373e.Name = __obf_14b83a20885153f0

	__obf_abf994b6ef65207d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_77397b469e57a5df()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_4bd755ce294a373e.UUID = __obf_abf994b6ef65207d

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_4bd755ce294a373e.OnCluster = __obf_5534fedf4db802f7

	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		__obf_362f223e10be187d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f3cb8727a9f0070b(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_4bd755ce294a373e.TableSchema = __obf_362f223e10be187d
	}

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_304d973d6051e40c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_4bd755ce294a373e.SubQuery = __obf_304d973d6051e40c
		__obf_4bd755ce294a373e.StatementEnd = __obf_304d973d6051e40c.End()
	}

	return __obf_4bd755ce294a373e, nil
}

// # CreateLiveViewStmt
// (ATTACH | CREATE) LIVE VIEW (IF NOT EXISTS)? tableIdentifier uuidClause?
// clusterClause? (WITH TIMEOUT DECIMAL_LITERAL?)? destinationClause? tableSchemaClause? subqueryClause
func (__obf_6c08726dd835665f *Parser) __obf_be88f0282faf574f(__obf_ec144168e09b07ef Pos) (*CreateLiveView, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordLive); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordView); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_17cdd0b019d8b5d8 := &CreateLiveView{CreatePos: __obf_ec144168e09b07ef}
	// parse IF NOT EXISTS clause if exists
	var __obf_f9df8023208e8f14 error
	__obf_17cdd0b019d8b5d8.IfNotExists, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_17cdd0b019d8b5d8.Name = __obf_14b83a20885153f0

	// try parse UUID clause if exists
	__obf_abf994b6ef65207d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_77397b469e57a5df()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_17cdd0b019d8b5d8.UUID = __obf_abf994b6ef65207d
	// parse ON CLUSTER clause if exists
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_17cdd0b019d8b5d8.OnCluster = __obf_5534fedf4db802f7

	__obf_fc5bba05021121eb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9462605dfebe4c28(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_17cdd0b019d8b5d8.WithTimeout = __obf_fc5bba05021121eb

	if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTo) {
		__obf_654c1c77295a283a, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_67d31fcfc5d9ec57(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_17cdd0b019d8b5d8.Destination = __obf_654c1c77295a283a
	}

	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindLParen) {
		__obf_362f223e10be187d, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f3cb8727a9f0070b(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_17cdd0b019d8b5d8.TableSchema = __obf_362f223e10be187d
	}

	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAs) {
		__obf_304d973d6051e40c, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_91dd7b96ab3852e8(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_17cdd0b019d8b5d8.SubQuery = __obf_304d973d6051e40c
		__obf_17cdd0b019d8b5d8.StatementEnd = __obf_304d973d6051e40c.End()
	}

	return __obf_17cdd0b019d8b5d8, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_9462605dfebe4c28(__obf_ec144168e09b07ef Pos) (*WithTimeoutClause, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordWith) {
		return nil, nil // nolint
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTimeout); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_fc5bba05021121eb := &WithTimeoutClause{WithTimeoutPos: __obf_ec144168e09b07ef}

	if __obf_6c08726dd835665f.__obf_cd8743658787109f(TokenKindInt) {
		__obf_5ecfc8bdc827adb0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_b84915b7d75ca0c2(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_fc5bba05021121eb.Number = __obf_5ecfc8bdc827adb0
	}

	return __obf_fc5bba05021121eb, nil
}
