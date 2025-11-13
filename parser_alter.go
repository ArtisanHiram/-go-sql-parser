package __obf_5c48c36c492a1059

import (
	"errors"
	"fmt"
)

func (__obf_6c08726dd835665f *Parser) __obf_037a485eeb9ef655(__obf_ec144168e09b07ef Pos) (*AlterTable, error) {
	__obf_e6a1f1a6cf05917f := &AlterTable{
		AlterPos:   __obf_ec144168e09b07ef,
		AlterExprs: make([]AlterTableClause, 0),
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_e6a1f1a6cf05917f.TableIdentifier = __obf_14b83a20885153f0
	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_e6a1f1a6cf05917f.OnCluster = __obf_5534fedf4db802f7

	for !__obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_c2376e843bddd871() {
		var __obf_1e202f58f7ecbf42 AlterTableClause
		switch {
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAdd):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5d298540313f56d9(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDrop):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_577b4c1032988349(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordAttach):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_f68c0160fc2d01d1(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDetach):
			_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_6e76de5f7c523236(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordFreeze):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_ab5c577440bfec48(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRemove):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_657679b8d5e87db2(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRename):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_76d00a7a29055be3(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordClear):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_3ff51a5178b2a5da(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordModify):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_183dc6f3ce14e8e4(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordReplace):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_c7c21269cca7d731(__obf_6c08726dd835665f.Start())
		case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordMaterialize):
			__obf_1e202f58f7ecbf42, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_5744f861bdfe222f(__obf_6c08726dd835665f.Start())
		default:
			return nil, errors.New("expected token: ADD|DROP|ATTACH|DETACH|FREEZE|REMOVE|CLEAR")
		}
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_e6a1f1a6cf05917f.AlterExprs = append(__obf_e6a1f1a6cf05917f.AlterExprs, __obf_1e202f58f7ecbf42)
		if __obf_6c08726dd835665f.__obf_e84f5d6ccb7f9034(TokenKindComma) == nil {
			break
		}
	}
	if len(__obf_e6a1f1a6cf05917f.AlterExprs) == 0 {
		return nil, errors.New("expected token: ADD|DROP")
	}
	__obf_e6a1f1a6cf05917f.StatementEnd = __obf_e6a1f1a6cf05917f.AlterExprs[len(__obf_e6a1f1a6cf05917f.AlterExprs)-1].End()

	return __obf_e6a1f1a6cf05917f, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_5d298540313f56d9(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAdd); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordColumn):
		return __obf_6c08726dd835665f.__obf_6741072ae05876ec(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIndex):
		return __obf_6c08726dd835665f.__obf_db864921e8601eeb(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordProjection):
		return __obf_6c08726dd835665f.__obf_1efe0c63118368b6(__obf_ec144168e09b07ef)
	default:
		return nil, errors.New("expected token: COLUMN|INDEX|PROJECTION")
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_6741072ae05876ec(__obf_ec144168e09b07ef Pos) (*AlterTableAddColumn, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordColumn); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_2d83786634545e37, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_45b9c150b55fd597, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2d0ebefc28f6e551(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_72000b815a469a34 := __obf_45b9c150b55fd597.End()

	__obf_52d1d77531f07ec0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_3af71536769bc480()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_52d1d77531f07ec0 != nil {
		__obf_72000b815a469a34 = __obf_52d1d77531f07ec0.End()
	}

	return &AlterTableAddColumn{
		AddPos:       __obf_ec144168e09b07ef,
		StatementEnd: __obf_72000b815a469a34,
		Column:       __obf_45b9c150b55fd597,
		IfNotExists:  __obf_2d83786634545e37,
		After:        __obf_52d1d77531f07ec0,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_db864921e8601eeb(__obf_ec144168e09b07ef Pos) (*AlterTableAddIndex, error) {
	__obf_d6c1275a7907851c := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordIndex); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_2d83786634545e37, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_003f2b4d99fd2201, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_936231be805222ff(__obf_d6c1275a7907851c)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_72000b815a469a34 := __obf_003f2b4d99fd2201.End()
	__obf_52d1d77531f07ec0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_3af71536769bc480()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_52d1d77531f07ec0 != nil {
		__obf_72000b815a469a34 = __obf_52d1d77531f07ec0.End()
	}
	return &AlterTableAddIndex{
		AddPos:       __obf_ec144168e09b07ef,
		StatementEnd: __obf_72000b815a469a34,
		IfNotExists:  __obf_2d83786634545e37,
		Index:        __obf_003f2b4d99fd2201,
		After:        __obf_52d1d77531f07ec0,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ab1ae1d0ceb8adf2(__obf_ec144168e09b07ef Pos) (*ProjectionOrderByClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordOrder); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordBy); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_21d099fed1f769ef, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ProjectionOrderByClause{
		OrderByPos: __obf_ec144168e09b07ef,
		Columns:    __obf_21d099fed1f769ef,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_b21fbe963ee8f78a(__obf_ec144168e09b07ef Pos) (*ProjectionSelectStmt, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindLParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7d19f2d921cbc309, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_467482170633e889(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordSelect); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_21d099fed1f769ef, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_be23d422ad6b34a4(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_9eb9c6048386a3ff, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_8922a329206ac36e(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_caf0045a4881ae5b, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_ab1ae1d0ceb8adf2(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_8374da3dda57f147 := __obf_6c08726dd835665f.__obf_558426060b1e63dd()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_36d8de84971f286a(TokenKindRParen); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &ProjectionSelectStmt{
		LeftParenPos:  __obf_ec144168e09b07ef,
		RightParenPos: __obf_8374da3dda57f147.Pos,
		With:          __obf_7d19f2d921cbc309,
		SelectColumns: __obf_21d099fed1f769ef,
		GroupBy:       __obf_9eb9c6048386a3ff,
		OrderBy:       __obf_caf0045a4881ae5b,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c2e4c97bd836bcb1(__obf_ec144168e09b07ef Pos) (*TableProjection, error) {
	__obf_60877949df30a7c3, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_ec144168e09b07ef)
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_0cfdc22a81fb2ec1, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_b21fbe963ee8f78a(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return &TableProjection{
		ProjectionPos: __obf_ec144168e09b07ef,
		Identifier:    __obf_60877949df30a7c3,
		Select:        __obf_0cfdc22a81fb2ec1,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_1efe0c63118368b6(__obf_ec144168e09b07ef Pos) (*AlterTableAddProjection, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordProjection); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_2d83786634545e37, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_f693198e33013f39()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_fcc70c106af2ef34, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c2e4c97bd836bcb1(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_72000b815a469a34 := __obf_fcc70c106af2ef34.End()
	__obf_52d1d77531f07ec0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_3af71536769bc480()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_52d1d77531f07ec0 != nil {
		__obf_72000b815a469a34 = __obf_52d1d77531f07ec0.End()
	}
	return &AlterTableAddProjection{
		AddPos:          __obf_ec144168e09b07ef,
		StatementEnd:    __obf_72000b815a469a34,
		IfNotExists:     __obf_2d83786634545e37,
		TableProjection: __obf_fcc70c106af2ef34,
		After:           __obf_52d1d77531f07ec0,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_936231be805222ff(__obf_ec144168e09b07ef Pos) (*TableIndex, error) {
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_dbeef39b9d00cf40, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_9313b53838e90258(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	var __obf_525792c9e55240e9 Expr
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordType) {
		__obf_525792c9e55240e9, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_bfc15a102f6384c3(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	var __obf_7737418cb37c6fde *NumberLiteral
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordGranularity) {
		__obf_7737418cb37c6fde, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_b84915b7d75ca0c2(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	return &TableIndex{
		IndexPos:    __obf_ec144168e09b07ef,
		Name:        __obf_90fcaf5938886ced,
		ColumnExpr:  __obf_dbeef39b9d00cf40,
		ColumnType:  __obf_525792c9e55240e9,
		Granularity: __obf_7737418cb37c6fde,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_577b4c1032988349(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDrop); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordColumn), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIndex), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordProjection):
		return __obf_6c08726dd835665f.__obf_0f494f163cb19160(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDetached), __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPartition):
		return __obf_6c08726dd835665f.__obf_682612889d05b6c1(__obf_ec144168e09b07ef)
	default:
		return nil, errors.New("expected keyword: COLUMN|INDEX|PROJECTION|DETACHED|PARTITION")
	}
}

// Syntax: ALTER TABLE DETACH partitionClause
func (__obf_6c08726dd835665f *Parser) __obf_6e76de5f7c523236(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	__obf_fbd89bb44dc606f3 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordPartition); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7c2d28014c13e4d8 := &PartitionClause{
		PartitionPos: __obf_fbd89bb44dc606f3,
	}
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7c2d28014c13e4d8.Expr = __obf_59d5298954456b06

	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e7671c889a0d846c(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &AlterTableDetachPartition{
		DetachPos: __obf_ec144168e09b07ef,
		Partition: __obf_7c2d28014c13e4d8,
		Settings:  __obf_de2a52a6d451d493,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_05e1e036ee3e0a00(__obf_ec144168e09b07ef Pos) (*PartitionClause, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPartition) {
		return nil, nil // nolint
	}
	return __obf_6c08726dd835665f.__obf_0d6e6e7b9982996f(__obf_ec144168e09b07ef)
}

func (__obf_6c08726dd835665f *Parser) __obf_0d6e6e7b9982996f(__obf_ec144168e09b07ef Pos) (*PartitionClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordPartition); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_7c2d28014c13e4d8 := &PartitionClause{
		PartitionPos: __obf_ec144168e09b07ef,
	}
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordId) {
		__obf_6e8b7faf4c6ed937, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_87dafa4bf99a9adb(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_7c2d28014c13e4d8.ID = __obf_6e8b7faf4c6ed937
	} else if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAll) {
		__obf_7c2d28014c13e4d8.All = true
	} else {
		__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_7c2d28014c13e4d8.Expr = __obf_59d5298954456b06
	}
	return __obf_7c2d28014c13e4d8, nil
}

// Syntax: ALTER TABLE ATTACH partitionClause (FROM tableIdentifier)?
func (__obf_6c08726dd835665f *Parser) __obf_f68c0160fc2d01d1(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	__obf_e6a1f1a6cf05917f := &AlterTableAttachPartition{AttachPos: __obf_ec144168e09b07ef}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordAttach); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0d6e6e7b9982996f(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_e6a1f1a6cf05917f.Partition = __obf_7c2d28014c13e4d8
	// FROM [db.]table?
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordFrom) {
		__obf_14b83a20885153f0, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_e6a1f1a6cf05917f.From = __obf_14b83a20885153f0
	}
	return __obf_e6a1f1a6cf05917f, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_0f494f163cb19160(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	var __obf_6e0d357bd2f4b91d string
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordColumn):
		__obf_6e0d357bd2f4b91d = KeywordColumn
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIndex):
		__obf_6e0d357bd2f4b91d = KeywordIndex
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordProjection):
		__obf_6e0d357bd2f4b91d = KeywordProjection
	default:
		return nil, fmt.Errorf("expected token: COLUMN|INDEX|PROJECTION, but got %s", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch __obf_6e0d357bd2f4b91d {
	case KeywordProjection:
		return &AlterTableDropProjection{
			DropPos:        __obf_ec144168e09b07ef,
			ProjectionName: __obf_90fcaf5938886ced,
			IfExists:       __obf_0b4347a80f291b2e,
		}, nil
	case KeywordColumn:
		return &AlterTableDropColumn{
			DropPos:    __obf_ec144168e09b07ef,
			ColumnName: __obf_90fcaf5938886ced,
			IfExists:   __obf_0b4347a80f291b2e,
		}, nil
	default:
		return &AlterTableDropIndex{
			DropPos:   __obf_ec144168e09b07ef,
			IndexName: __obf_90fcaf5938886ced,
			IfExists:  __obf_0b4347a80f291b2e,
		}, nil
	}
}

func (__obf_6c08726dd835665f *Parser) __obf_3af71536769bc480() (*NestedIdentifier, error) {
	if !__obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordAfter) {
		return nil, nil // nolint
	}

	return __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
}

// Syntax: ALTER TABLE DROP partitionClause
func (__obf_6c08726dd835665f *Parser) __obf_682612889d05b6c1(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	var __obf_37c427c132772e9e bool
	if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordDetached) {
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_37c427c132772e9e = true
	}
	__obf_fbd89bb44dc606f3 := __obf_6c08726dd835665f.Start()
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordPartition); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7c2d28014c13e4d8 := &PartitionClause{
		PartitionPos: __obf_fbd89bb44dc606f3,
	}
	__obf_59d5298954456b06, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bbe9d05e9b95e288(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_7c2d28014c13e4d8.Expr = __obf_59d5298954456b06

	__obf_de2a52a6d451d493, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_e7671c889a0d846c(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &AlterTableDropPartition{
		DropPos:     __obf_ec144168e09b07ef,
		Partition:   __obf_7c2d28014c13e4d8,
		HasDetached: __obf_37c427c132772e9e,
		Settings:    __obf_de2a52a6d451d493,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ab5c577440bfec48(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFreeze); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_e6a1f1a6cf05917f := &AlterTableFreezePartition{
		FreezePos:    __obf_ec144168e09b07ef,
		StatementEnd: __obf_6c08726dd835665f.Start(),
	}
	if __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordPartition) {
		__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0d6e6e7b9982996f(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_e6a1f1a6cf05917f.Partition = __obf_7c2d28014c13e4d8
		__obf_e6a1f1a6cf05917f.StatementEnd = __obf_7c2d28014c13e4d8.End()
	}

	return __obf_e6a1f1a6cf05917f, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_657679b8d5e87db2(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRemove); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTtl); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &AlterTableRemoveTTL{
		RemovePos:    __obf_ec144168e09b07ef,
		StatementEnd: __obf_6c08726dd835665f.Start(),
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_3ff51a5178b2a5da(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordClear); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	return __obf_6c08726dd835665f.__obf_7711b8a992292f80(__obf_ec144168e09b07ef)
}

// Syntax: ALTER TABLE CLEAR COLUMN|INDEX|PROJECTION (IF EXISTS)? nestedIdentifier (IN partitionClause)?
func (__obf_6c08726dd835665f *Parser) __obf_7711b8a992292f80(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	var __obf_6e0d357bd2f4b91d string
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordColumn):
		__obf_6e0d357bd2f4b91d = KeywordColumn
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIndex):
		__obf_6e0d357bd2f4b91d = KeywordIndex
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordProjection):
		__obf_6e0d357bd2f4b91d = KeywordProjection
	default:
		return nil, fmt.Errorf("expected keyword: COLUMN|INDEX|PROJECTION, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_72000b815a469a34 := __obf_90fcaf5938886ced.End()

	var __obf_7c2d28014c13e4d8 *PartitionClause
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIn) {
		__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_05e1e036ee3e0a00(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		if __obf_7c2d28014c13e4d8 != nil {
			__obf_72000b815a469a34 = __obf_7c2d28014c13e4d8.End()
		}
	}

	switch __obf_6e0d357bd2f4b91d {
	case KeywordProjection:
		return &AlterTableClearProjection{
			ClearPos:       __obf_ec144168e09b07ef,
			StatementEnd:   __obf_72000b815a469a34,
			IfExists:       __obf_0b4347a80f291b2e,
			ProjectionName: __obf_90fcaf5938886ced,
			PartitionExpr:  __obf_7c2d28014c13e4d8,
		}, nil
	case KeywordColumn:
		return &AlterTableClearColumn{
			ClearPos:      __obf_ec144168e09b07ef,
			StatementEnd:  __obf_72000b815a469a34,
			IfExists:      __obf_0b4347a80f291b2e,
			ColumnName:    __obf_90fcaf5938886ced,
			PartitionExpr: __obf_7c2d28014c13e4d8,
		}, nil
	default:
		return &AlterTableClearIndex{
			ClearPos:      __obf_ec144168e09b07ef,
			StatementEnd:  __obf_72000b815a469a34,
			IfExists:      __obf_0b4347a80f291b2e,
			IndexName:     __obf_90fcaf5938886ced,
			PartitionExpr: __obf_7c2d28014c13e4d8,
		}, nil
	}
}

// Syntax: ALTER TABLE RENAME COLUMN (IF EXISTS)? nestedIdentifier TO nestedIdentifier
func (__obf_6c08726dd835665f *Parser) __obf_76d00a7a29055be3(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRename); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordColumn); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_5fdc074bfdf451b5, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTo); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0c04b5460272acf4, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &AlterTableRenameColumn{
		RenamePos:     __obf_ec144168e09b07ef,
		IfExists:      __obf_0b4347a80f291b2e,
		OldColumnName: __obf_5fdc074bfdf451b5,
		NewColumnName: __obf_0c04b5460272acf4,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_183dc6f3ce14e8e4(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordModify); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordColumn):
		return __obf_6c08726dd835665f.__obf_8d97b0b2ce379285(__obf_ec144168e09b07ef)
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordTtl):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_f5d533df5974d3bb, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_bb903a211c0fb2aa(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		return &AlterTableModifyTTL{
			ModifyPos:    __obf_ec144168e09b07ef,
			StatementEnd: __obf_f5d533df5974d3bb.End(),
			TTL:          __obf_f5d533df5974d3bb,
		}, nil
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordQuery):
		_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()
		__obf_38f793cf32eb41c3, _ := __obf_6c08726dd835665f.__obf_eb6d5fb8ab721753(__obf_ec144168e09b07ef)
		return &AlterTableModifyQuery{
			ModifyPos:    __obf_ec144168e09b07ef,
			StatementEnd: __obf_38f793cf32eb41c3.End(),
			SelectExpr:   __obf_38f793cf32eb41c3,
		}, nil
	default:
		return nil, fmt.Errorf("expected keyword: COLUMN|TTL|QUERY, but got %q",
			__obf_6c08726dd835665f.__obf_558426060b1e63dd().String)
	}

}

// syntax: MODIFY COLUMN (IF EXISTS)? tableColumnDfnt
func (__obf_6c08726dd835665f *Parser) __obf_8d97b0b2ce379285(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordColumn); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	// at least parse out column name
	__obf_45b9c150b55fd597, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_2d0ebefc28f6e551(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_c80646f17aeda715 := &AlterTableModifyColumn{
		ModifyPos:    __obf_ec144168e09b07ef,
		StatementEnd: __obf_45b9c150b55fd597.End(),
		IfExists:     __obf_0b4347a80f291b2e,
		Column:       __obf_45b9c150b55fd597,
	}

	// syntax: MODIFY COLUMN (IF EXISTS)? nestedIdentifier REMOVE tableColumnPropertyType
	__obf_d8d85967e7103a11, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_800f8e59932bf56b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_c80646f17aeda715.RemovePropertyType = __obf_d8d85967e7103a11

	return __obf_c80646f17aeda715, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_800f8e59932bf56b(__obf_ec144168e09b07ef Pos) (*RemovePropertyType, error) {
	if !__obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordRemove) {
		return nil, nil
	}

	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordRemove); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_1b67b9815fdbf7de, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_c91e4458a3910241(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &RemovePropertyType{
		RemovePos:    __obf_ec144168e09b07ef,
		PropertyType: __obf_1b67b9815fdbf7de,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_c7c21269cca7d731(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordReplace); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0d6e6e7b9982996f(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	if __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordFrom); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_e9254738d691bb46, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &AlterTableReplacePartition{
		ReplacePos: __obf_ec144168e09b07ef,
		Partition:  __obf_7c2d28014c13e4d8,
		Table:      __obf_e9254738d691bb46,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_5744f861bdfe222f(__obf_ec144168e09b07ef Pos) (AlterTableClause, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordMaterialize); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	var __obf_6e0d357bd2f4b91d string
	switch {
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordIndex):
		__obf_6e0d357bd2f4b91d = KeywordIndex
	case __obf_6c08726dd835665f.__obf_01727705d155e7f0(KeywordProjection):
		__obf_6e0d357bd2f4b91d = KeywordProjection
	default:
		return nil, fmt.Errorf("expected keyword: INDEX|PROJECTION, but got %q", __obf_6c08726dd835665f.__obf_4e57fd599e2f7f61())
	}
	_ = __obf_6c08726dd835665f.__obf_2353297a02ec86f0.__obf_96ef9a92c329743d()

	__obf_0b4347a80f291b2e, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ParseNestedIdentifier(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	__obf_72000b815a469a34 := __obf_90fcaf5938886ced.End()
	var __obf_7c2d28014c13e4d8 *PartitionClause
	if __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordIn) {
		__obf_7c2d28014c13e4d8, __obf_f9df8023208e8f14 = __obf_6c08726dd835665f.__obf_05e1e036ee3e0a00(__obf_6c08726dd835665f.Start())
		if __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
		__obf_72000b815a469a34 = __obf_7c2d28014c13e4d8.End()
	}
	if __obf_6e0d357bd2f4b91d == KeywordIndex {
		return &AlterTableMaterializeIndex{
			MaterializedPos: __obf_ec144168e09b07ef,
			StatementEnd:    __obf_72000b815a469a34,
			IfExists:        __obf_0b4347a80f291b2e,
			IndexName:       __obf_90fcaf5938886ced,
			Partition:       __obf_7c2d28014c13e4d8,
		}, nil
	}
	return &AlterTableMaterializeProjection{
		MaterializedPos: __obf_ec144168e09b07ef,
		StatementEnd:    __obf_72000b815a469a34,
		IfExists:        __obf_0b4347a80f291b2e,
		ProjectionName:  __obf_90fcaf5938886ced,
		Partition:       __obf_7c2d28014c13e4d8,
	}, nil
}
