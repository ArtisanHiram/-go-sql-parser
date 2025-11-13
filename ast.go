package __obf_5c48c36c492a1059

import (
	"fmt"
	"strings"
)

type OrderDirection string

const (
	OrderDirectionNone OrderDirection = ""
	OrderDirectionAsc  OrderDirection = "ASC"
	OrderDirectionDesc OrderDirection = "DESC"
)

type Expr interface {
	Start() Pos
	End() Pos
	String() string
	Accept(__obf_df30fd40f64e3df6 ASTVisitor) error
}

type Key struct {
	__obf_90a4bf0f7d565865 Pos
	__obf_4806eb5085216a49 Pos
	ConstraintName         *Ident
	ConstraintType         string
	Columns                *ColumnExprList
}

func (__obf_9b3d41a74ade1743 *Key) Start() Pos {
	return __obf_9b3d41a74ade1743.__obf_90a4bf0f7d565865
}

func (__obf_9b3d41a74ade1743 *Key) End() Pos {
	return __obf_9b3d41a74ade1743.__obf_4806eb5085216a49
}

func (__obf_9b3d41a74ade1743 *Key) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_9b3d41a74ade1743.ConstraintName != nil {
		__obf_81f411180e00afa5.WriteString(fmt.Sprintf("CONSTRAINT %s ", __obf_9b3d41a74ade1743.ConstraintName.String()))
	}
	__obf_81f411180e00afa5.WriteString(__obf_9b3d41a74ade1743.ConstraintType)
	__obf_81f411180e00afa5.WriteString(" ")
	__obf_81f411180e00afa5.WriteString("(")
	__obf_81f411180e00afa5.WriteString(__obf_9b3d41a74ade1743.Columns.String())
	__obf_81f411180e00afa5.WriteString(")")
	return __obf_81f411180e00afa5.String()
}

func (__obf_9b3d41a74ade1743 *Key) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	return __obf_df30fd40f64e3df6.VisitKey(__obf_9b3d41a74ade1743)
}

type DDL interface {
	Expr
	Type() string
}

type SelectItem struct {
	Expr Expr
	// Please refer: https://clickhouse.com/docs/en/sql-reference/statements/select#select-modifiers
	Modifiers []*FunctionExpr
	Alias     *Ident
}

func (__obf_0c5b8095bb1bcae5 *SelectItem) Start() Pos {
	return __obf_0c5b8095bb1bcae5.Expr.Start()
}

func (__obf_0c5b8095bb1bcae5 *SelectItem) End() Pos {
	if __obf_0c5b8095bb1bcae5.Alias != nil {
		return __obf_0c5b8095bb1bcae5.Alias.End()
	}
	if len(__obf_0c5b8095bb1bcae5.Modifiers) > 0 {
		return __obf_0c5b8095bb1bcae5.Modifiers[len(__obf_0c5b8095bb1bcae5.Modifiers)-1].End()
	}
	return __obf_0c5b8095bb1bcae5.Expr.End()
}

func (__obf_0c5b8095bb1bcae5 *SelectItem) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Expr.String())
	for _, __obf_6b5b9116b4bb5d66 := range __obf_0c5b8095bb1bcae5.Modifiers {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_6b5b9116b4bb5d66.String())
	}
	if __obf_0c5b8095bb1bcae5.Alias != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Alias.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SelectItem) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for _, __obf_6b5b9116b4bb5d66 := range __obf_0c5b8095bb1bcae5.Modifiers {
		if __obf_f9df8023208e8f14 := __obf_6b5b9116b4bb5d66.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Alias != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Alias.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSelectItem(__obf_0c5b8095bb1bcae5)
}

type OperationExpr struct {
	OperationPos Pos
	Kind         TokenKind
}

func (__obf_c9a698edfa647e78 *OperationExpr) Start() Pos {
	return __obf_c9a698edfa647e78.OperationPos
}

func (__obf_c9a698edfa647e78 *OperationExpr) End() Pos {
	return __obf_c9a698edfa647e78.OperationPos + Pos(len(__obf_c9a698edfa647e78.Kind))
}

func (__obf_c9a698edfa647e78 *OperationExpr) String() string {
	return strings.ToUpper(string(__obf_c9a698edfa647e78.Kind))
}

func (__obf_c9a698edfa647e78 *OperationExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	return __obf_df30fd40f64e3df6.VisitOperationExpr(__obf_c9a698edfa647e78)
}

type TernaryOperation struct {
	Condition Expr
	TrueExpr  Expr
	FalseExpr Expr
}

func (__obf_53d0a43f0057ca12 *TernaryOperation) Start() Pos {
	return __obf_53d0a43f0057ca12.Condition.Start()
}

func (__obf_53d0a43f0057ca12 *TernaryOperation) End() Pos {
	return __obf_53d0a43f0057ca12.FalseExpr.End()
}

func (__obf_53d0a43f0057ca12 *TernaryOperation) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Condition.String())
	__obf_81f411180e00afa5.WriteString(" ? ")
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.TrueExpr.String())
	__obf_81f411180e00afa5.WriteString(" : ")
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.FalseExpr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TernaryOperation) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.TrueExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.FalseExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Condition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTernaryExpr(__obf_53d0a43f0057ca12)
}

type BinaryOperation struct {
	LeftExpr  Expr
	Operation TokenKind
	RightExpr Expr
	HasGlobal bool
	HasNot    bool
}

func (__obf_6c08726dd835665f *BinaryOperation) Start() Pos {
	return __obf_6c08726dd835665f.LeftExpr.Start()
}

func (__obf_6c08726dd835665f *BinaryOperation) End() Pos {
	return __obf_6c08726dd835665f.RightExpr.End()
}

func (__obf_6c08726dd835665f *BinaryOperation) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.LeftExpr.String())
	if __obf_6c08726dd835665f.Operation != TokenKindDash {
		__obf_81f411180e00afa5.WriteByte(' ')
	}
	if __obf_6c08726dd835665f.HasNot {
		__obf_81f411180e00afa5.WriteString("NOT ")
	} else if __obf_6c08726dd835665f.HasGlobal {
		__obf_81f411180e00afa5.WriteString("GLOBAL ")
	}
	__obf_81f411180e00afa5.WriteString(string(__obf_6c08726dd835665f.Operation))
	if __obf_6c08726dd835665f.Operation != TokenKindDash {
		__obf_81f411180e00afa5.WriteByte(' ')
	}
	__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.RightExpr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *BinaryOperation) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.LeftExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.RightExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitBinaryExpr(__obf_6c08726dd835665f)
}

type IndexOperation struct {
	Object    Expr
	Operation TokenKind
	Index     Expr
}

func (__obf_24e20f5c1f551690 *IndexOperation) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_24e20f5c1f551690)
	defer __obf_df30fd40f64e3df6.Leave(__obf_24e20f5c1f551690)
	if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.Object.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.Index.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitIndexOperation(__obf_24e20f5c1f551690)
}

func (__obf_24e20f5c1f551690 *IndexOperation) Start() Pos {
	return __obf_24e20f5c1f551690.Object.Start()
}

func (__obf_24e20f5c1f551690 *IndexOperation) End() Pos {
	return __obf_24e20f5c1f551690.Index.End()
}

func (__obf_24e20f5c1f551690 *IndexOperation) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.Object.String())
	__obf_81f411180e00afa5.WriteString(string(__obf_24e20f5c1f551690.Operation))
	__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.Index.String())
	return __obf_81f411180e00afa5.String()
}

type JoinTableExpr struct {
	Table        *TableExpr
	StatementEnd Pos
	SampleRatio  *SampleClause
	HasFinal     bool
}

func (__obf_43c5af23a40588a8 *JoinTableExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43c5af23a40588a8)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43c5af23a40588a8)
	if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_43c5af23a40588a8.SampleRatio != nil {
		return __obf_43c5af23a40588a8.SampleRatio.Accept(__obf_df30fd40f64e3df6)
	}
	return __obf_df30fd40f64e3df6.VisitJoinTableExpr(__obf_43c5af23a40588a8)
}

func (__obf_43c5af23a40588a8 *JoinTableExpr) Start() Pos {
	return __obf_43c5af23a40588a8.Table.Start()
}

func (__obf_43c5af23a40588a8 *JoinTableExpr) End() Pos {
	return __obf_43c5af23a40588a8.StatementEnd
}

func (__obf_43c5af23a40588a8 *JoinTableExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.Table.String())
	if __obf_43c5af23a40588a8.SampleRatio != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.SampleRatio.String())
	}
	if __obf_43c5af23a40588a8.HasFinal {
		__obf_81f411180e00afa5.WriteString(" FINAL")
	}
	return __obf_81f411180e00afa5.String()
}

type AlterTableClause interface {
	Expr
	AlterType() string
}

type AlterTable struct {
	AlterPos        Pos
	StatementEnd    Pos
	TableIdentifier *TableIdentifier
	OnCluster       *ClusterClause
	AlterExprs      []AlterTableClause
}

func (__obf_573ad7930474241c *AlterTable) Start() Pos {
	return __obf_573ad7930474241c.AlterPos
}

func (__obf_573ad7930474241c *AlterTable) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTable) Type() string {
	return "ALTER TABLE"
}

func (__obf_573ad7930474241c *AlterTable) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ALTER TABLE ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.TableIdentifier.String())
	if __obf_573ad7930474241c.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.OnCluster.String())
	}
	for __obf_24e20f5c1f551690, __obf_59d5298954456b06 := range __obf_573ad7930474241c.AlterExprs {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_59d5298954456b06.String())
		if __obf_24e20f5c1f551690 != len(__obf_573ad7930474241c.AlterExprs)-1 {
			__obf_81f411180e00afa5.WriteString(",")
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTable) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.TableIdentifier.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}

	for _, __obf_59d5298954456b06 := range __obf_573ad7930474241c.AlterExprs {
		if __obf_f9df8023208e8f14 := __obf_59d5298954456b06.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTable(__obf_573ad7930474241c)
}

type AlterTableAttachPartition struct {
	AttachPos Pos

	Partition *PartitionClause
	From      *TableIdentifier
}

func (__obf_573ad7930474241c *AlterTableAttachPartition) Start() Pos {
	return __obf_573ad7930474241c.AttachPos
}

func (__obf_573ad7930474241c *AlterTableAttachPartition) End() Pos {
	if __obf_573ad7930474241c.From != nil {
		return __obf_573ad7930474241c.From.End()
	}
	return __obf_573ad7930474241c.Partition.End()
}

func (__obf_573ad7930474241c *AlterTableAttachPartition) AlterType() string {
	return "ATTACH_PARTITION"
}

func (__obf_573ad7930474241c *AlterTableAttachPartition) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ATTACH ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	if __obf_573ad7930474241c.From != nil {
		__obf_81f411180e00afa5.WriteString(" FROM ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.From.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableAttachPartition) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.From != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.From.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableAttachPartition(__obf_573ad7930474241c)
}

type AlterTableDetachPartition struct {
	DetachPos Pos
	Partition *PartitionClause
	Settings  *SettingsClause
}

func (__obf_573ad7930474241c *AlterTableDetachPartition) Start() Pos {
	return __obf_573ad7930474241c.DetachPos
}

func (__obf_573ad7930474241c *AlterTableDetachPartition) End() Pos {
	return __obf_573ad7930474241c.Partition.End()
}

func (__obf_573ad7930474241c *AlterTableDetachPartition) AlterType() string {
	return "DETACH_PARTITION"
}

func (__obf_573ad7930474241c *AlterTableDetachPartition) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DETACH ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	if __obf_573ad7930474241c.Settings != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Settings.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableDetachPartition) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.Settings != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Settings.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableDetachPartition(__obf_573ad7930474241c)
}

type AlterTableDropPartition struct {
	DropPos     Pos
	HasDetached bool
	Partition   *PartitionClause
	Settings    *SettingsClause
}

func (__obf_573ad7930474241c *AlterTableDropPartition) Start() Pos {
	return __obf_573ad7930474241c.DropPos
}

func (__obf_573ad7930474241c *AlterTableDropPartition) End() Pos {
	if __obf_573ad7930474241c.Settings != nil {
		__obf_573ad7930474241c.Settings.End()
	}
	return __obf_573ad7930474241c.Partition.End()
}

func (__obf_573ad7930474241c *AlterTableDropPartition) AlterType() string {
	return "DROP_PARTITION"
}

func (__obf_573ad7930474241c *AlterTableDropPartition) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP ")
	if __obf_573ad7930474241c.HasDetached {
		__obf_81f411180e00afa5.WriteString("DETACHED ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	if __obf_573ad7930474241c.Settings != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Settings.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableDropPartition) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableDropPartition(__obf_573ad7930474241c)
}

type AlterTableMaterializeProjection struct {
	MaterializedPos Pos
	StatementEnd    Pos
	IfExists        bool
	ProjectionName  *NestedIdentifier
	Partition       *PartitionClause
}

func (__obf_573ad7930474241c *AlterTableMaterializeProjection) Start() Pos {
	return __obf_573ad7930474241c.MaterializedPos
}

func (__obf_573ad7930474241c *AlterTableMaterializeProjection) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableMaterializeProjection) AlterType() string {
	return "MATERIALIZE_PROJECTION"
}

func (__obf_573ad7930474241c *AlterTableMaterializeProjection) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("MATERIALIZE PROJECTION")

	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString(" IF EXISTS")
	}
	__obf_81f411180e00afa5.WriteString(" ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ProjectionName.String())
	if __obf_573ad7930474241c.Partition != nil {
		__obf_81f411180e00afa5.WriteString(" IN ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableMaterializeProjection) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ProjectionName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.Partition != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableMaterializeProjection(__obf_573ad7930474241c)
}

type AlterTableMaterializeIndex struct {
	MaterializedPos Pos
	StatementEnd    Pos
	IfExists        bool
	IndexName       *NestedIdentifier
	Partition       *PartitionClause
}

func (__obf_573ad7930474241c *AlterTableMaterializeIndex) Start() Pos {
	return __obf_573ad7930474241c.MaterializedPos
}

func (__obf_573ad7930474241c *AlterTableMaterializeIndex) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableMaterializeIndex) AlterType() string {
	return "MATERIALIZE_INDEX"
}

func (__obf_573ad7930474241c *AlterTableMaterializeIndex) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("MATERIALIZE INDEX")

	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString(" IF EXISTS")
	}
	__obf_81f411180e00afa5.WriteString(" ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.IndexName.String())
	if __obf_573ad7930474241c.Partition != nil {
		__obf_81f411180e00afa5.WriteString(" IN ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableMaterializeIndex) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.IndexName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.Partition != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableMaterializeIndex(__obf_573ad7930474241c)
}

type AlterTableFreezePartition struct {
	FreezePos    Pos
	StatementEnd Pos
	Partition    *PartitionClause
}

func (__obf_573ad7930474241c *AlterTableFreezePartition) Start() Pos {
	return __obf_573ad7930474241c.FreezePos
}

func (__obf_573ad7930474241c *AlterTableFreezePartition) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableFreezePartition) AlterType() string {
	return "FREEZE_PARTITION"
}

func (__obf_573ad7930474241c *AlterTableFreezePartition) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("FREEZE")
	if __obf_573ad7930474241c.Partition != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableFreezePartition) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_573ad7930474241c.Partition != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableFreezePartition(__obf_573ad7930474241c)
}

type AlterTableAddColumn struct {
	AddPos       Pos
	StatementEnd Pos

	Column      *ColumnDef
	IfNotExists bool
	After       *NestedIdentifier
}

func (__obf_573ad7930474241c *AlterTableAddColumn) Start() Pos {
	return __obf_573ad7930474241c.AddPos
}

func (__obf_573ad7930474241c *AlterTableAddColumn) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableAddColumn) AlterType() string {
	return "ADD_COLUMN"
}

func (__obf_573ad7930474241c *AlterTableAddColumn) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ADD COLUMN ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Column.String())
	if __obf_573ad7930474241c.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	if __obf_573ad7930474241c.After != nil {
		__obf_81f411180e00afa5.WriteString(" AFTER ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.After.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableAddColumn) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Column.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.After != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.After.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableAddColumn(__obf_573ad7930474241c)
}

type AlterTableAddIndex struct {
	AddPos       Pos
	StatementEnd Pos

	Index       *TableIndex
	IfNotExists bool
	After       *NestedIdentifier
}

func (__obf_573ad7930474241c *AlterTableAddIndex) Start() Pos {
	return __obf_573ad7930474241c.AddPos
}

func (__obf_573ad7930474241c *AlterTableAddIndex) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableAddIndex) AlterType() string {
	return "ADD_INDEX"
}

func (__obf_573ad7930474241c *AlterTableAddIndex) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ADD ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Index.String())
	if __obf_573ad7930474241c.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	if __obf_573ad7930474241c.After != nil {
		__obf_81f411180e00afa5.WriteString(" AFTER ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.After.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableAddIndex) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Index.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.After != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.After.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableAddIndex(__obf_573ad7930474241c)
}

type ProjectionOrderByClause struct {
	OrderByPos Pos
	Columns    *ColumnExprList
}

func (__obf_6c08726dd835665f *ProjectionOrderByClause) Start() Pos {
	return __obf_6c08726dd835665f.OrderByPos
}

func (__obf_6c08726dd835665f *ProjectionOrderByClause) End() Pos {
	return __obf_6c08726dd835665f.Columns.End()
}

func (__obf_6c08726dd835665f *ProjectionOrderByClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ORDER BY ")
	__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.Columns.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *ProjectionOrderByClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	return __obf_df30fd40f64e3df6.VisitProjectionOrderBy(__obf_6c08726dd835665f)
}

type ProjectionSelectStmt struct {
	LeftParenPos  Pos
	RightParenPos Pos
	With          *WithClause
	SelectColumns *ColumnExprList
	GroupBy       *GroupByClause
	OrderBy       *ProjectionOrderByClause
}

func (__obf_6c08726dd835665f *ProjectionSelectStmt) Start() Pos {
	return __obf_6c08726dd835665f.LeftParenPos

}

func (__obf_6c08726dd835665f *ProjectionSelectStmt) End() Pos {
	return __obf_6c08726dd835665f.RightParenPos
}

func (__obf_6c08726dd835665f *ProjectionSelectStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("(")
	if __obf_6c08726dd835665f.With != nil {
		__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.With.String())
		__obf_81f411180e00afa5.WriteByte(' ')
	}
	__obf_81f411180e00afa5.WriteString("SELECT ")
	__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.SelectColumns.String())
	if __obf_6c08726dd835665f.GroupBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.GroupBy.String())
	}
	if __obf_6c08726dd835665f.OrderBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.OrderBy.String())
	}
	__obf_81f411180e00afa5.WriteString(")")
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *ProjectionSelectStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	if __obf_6c08726dd835665f.With != nil {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.With.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.SelectColumns.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_6c08726dd835665f.GroupBy != nil {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.GroupBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_6c08726dd835665f.OrderBy != nil {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.OrderBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitProjectionSelect(__obf_6c08726dd835665f)
}

type TableProjection struct {
	ProjectionPos Pos
	Identifier    *NestedIdentifier
	Select        *ProjectionSelectStmt
}

func (__obf_53d0a43f0057ca12 *TableProjection) Start() Pos {
	return __obf_53d0a43f0057ca12.ProjectionPos
}

func (__obf_53d0a43f0057ca12 *TableProjection) End() Pos {
	return __obf_53d0a43f0057ca12.Select.End()
}

func (__obf_53d0a43f0057ca12 *TableProjection) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Identifier.String())
	__obf_81f411180e00afa5.WriteString(" ")
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Select.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TableProjection) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Identifier.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Select.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTableProjection(__obf_53d0a43f0057ca12)
}

type AlterTableAddProjection struct {
	AddPos       Pos
	StatementEnd Pos

	IfNotExists     bool
	TableProjection *TableProjection
	After           *NestedIdentifier
}

func (__obf_573ad7930474241c *AlterTableAddProjection) Start() Pos {
	return __obf_573ad7930474241c.AddPos
}

func (__obf_573ad7930474241c *AlterTableAddProjection) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableAddProjection) AlterType() string {
	return "ADD_PROJECTION"
}

func (__obf_573ad7930474241c *AlterTableAddProjection) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ADD PROJECTION ")
	if __obf_573ad7930474241c.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.TableProjection.String())
	if __obf_573ad7930474241c.After != nil {
		__obf_81f411180e00afa5.WriteString(" AFTER ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.After.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableAddProjection) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.TableProjection.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.After != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.After.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableAddProjection(__obf_573ad7930474241c)
}

type AlterTableDropColumn struct {
	DropPos    Pos
	ColumnName *NestedIdentifier
	IfExists   bool
}

func (__obf_573ad7930474241c *AlterTableDropColumn) Start() Pos {
	return __obf_573ad7930474241c.DropPos
}

func (__obf_573ad7930474241c *AlterTableDropColumn) End() Pos {
	return __obf_573ad7930474241c.ColumnName.End()
}

func (__obf_573ad7930474241c *AlterTableDropColumn) AlterType() string {
	return "DROP_COLUMN"
}

func (__obf_573ad7930474241c *AlterTableDropColumn) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP COLUMN ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ColumnName.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableDropColumn) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ColumnName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableDropColumn(__obf_573ad7930474241c)
}

type AlterTableDropIndex struct {
	DropPos   Pos
	IndexName *NestedIdentifier
	IfExists  bool
}

func (__obf_573ad7930474241c *AlterTableDropIndex) Start() Pos {
	return __obf_573ad7930474241c.DropPos
}

func (__obf_573ad7930474241c *AlterTableDropIndex) End() Pos {
	return __obf_573ad7930474241c.IndexName.End()
}

func (__obf_573ad7930474241c *AlterTableDropIndex) AlterType() string {
	return "DROP_INDEX"
}

func (__obf_573ad7930474241c *AlterTableDropIndex) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP INDEX ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.IndexName.String())
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString(" IF EXISTS")
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableDropIndex) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.IndexName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableDropIndex(__obf_573ad7930474241c)
}

type AlterTableDropProjection struct {
	DropPos        Pos
	ProjectionName *NestedIdentifier
	IfExists       bool
}

func (__obf_573ad7930474241c *AlterTableDropProjection) Start() Pos {
	return __obf_573ad7930474241c.DropPos
}

func (__obf_573ad7930474241c *AlterTableDropProjection) End() Pos {
	return __obf_573ad7930474241c.ProjectionName.End()
}

func (__obf_573ad7930474241c *AlterTableDropProjection) AlterType() string {
	return "DROP_PROJECTION"
}

func (__obf_573ad7930474241c *AlterTableDropProjection) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP PROJECTION ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ProjectionName.String())
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString(" IF EXISTS")
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableDropProjection) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ProjectionName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableDropProjection(__obf_573ad7930474241c)
}

type AlterTableRemoveTTL struct {
	RemovePos    Pos
	StatementEnd Pos
}

func (__obf_573ad7930474241c *AlterTableRemoveTTL) Start() Pos {
	return __obf_573ad7930474241c.RemovePos
}

func (__obf_573ad7930474241c *AlterTableRemoveTTL) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableRemoveTTL) AlterType() string {
	return "REMOVE_TTL"
}

func (__obf_573ad7930474241c *AlterTableRemoveTTL) String() string {
	return "REMOVE TTL"
}

func (__obf_573ad7930474241c *AlterTableRemoveTTL) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	return __obf_df30fd40f64e3df6.VisitAlterTableRemoveTTL(__obf_573ad7930474241c)
}

type AlterTableClearColumn struct {
	ClearPos     Pos
	StatementEnd Pos

	IfExists      bool
	ColumnName    *NestedIdentifier
	PartitionExpr *PartitionClause
}

func (__obf_573ad7930474241c *AlterTableClearColumn) Start() Pos {
	return __obf_573ad7930474241c.ClearPos
}

func (__obf_573ad7930474241c *AlterTableClearColumn) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableClearColumn) AlterType() string {
	return "CLEAR_COLUMN"
}

func (__obf_573ad7930474241c *AlterTableClearColumn) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CLEAR COLUMN ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ColumnName.String())
	if __obf_573ad7930474241c.PartitionExpr != nil {
		__obf_81f411180e00afa5.WriteString(" IN ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.PartitionExpr.String())
	}

	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableClearColumn) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ColumnName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.PartitionExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.PartitionExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableClearColumn(__obf_573ad7930474241c)
}

type AlterTableClearIndex struct {
	ClearPos     Pos
	StatementEnd Pos

	IfExists      bool
	IndexName     *NestedIdentifier
	PartitionExpr *PartitionClause
}

func (__obf_573ad7930474241c *AlterTableClearIndex) Start() Pos {
	return __obf_573ad7930474241c.ClearPos
}

func (__obf_573ad7930474241c *AlterTableClearIndex) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableClearIndex) AlterType() string {
	return "CLEAR_INDEX"
}

func (__obf_573ad7930474241c *AlterTableClearIndex) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CLEAR INDEX ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.IndexName.String())
	if __obf_573ad7930474241c.PartitionExpr != nil {
		__obf_81f411180e00afa5.WriteString(" IN ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.PartitionExpr.String())
	}

	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableClearIndex) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.IndexName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.PartitionExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.PartitionExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableClearIndex(__obf_573ad7930474241c)
}

type AlterTableClearProjection struct {
	ClearPos     Pos
	StatementEnd Pos

	IfExists       bool
	ProjectionName *NestedIdentifier
	PartitionExpr  *PartitionClause
}

func (__obf_573ad7930474241c *AlterTableClearProjection) Start() Pos {
	return __obf_573ad7930474241c.ClearPos
}

func (__obf_573ad7930474241c *AlterTableClearProjection) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableClearProjection) AlterType() string {
	return "CLEAR_PROJECTION"
}

func (__obf_573ad7930474241c *AlterTableClearProjection) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CLEAR PROJECTION ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ProjectionName.String())
	if __obf_573ad7930474241c.PartitionExpr != nil {
		__obf_81f411180e00afa5.WriteString(" IN ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.PartitionExpr.String())
	}

	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableClearProjection) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ProjectionName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.PartitionExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.PartitionExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableClearProjection(__obf_573ad7930474241c)
}

type AlterTableRenameColumn struct {
	RenamePos Pos

	IfExists      bool
	OldColumnName *NestedIdentifier
	NewColumnName *NestedIdentifier
}

func (__obf_573ad7930474241c *AlterTableRenameColumn) Start() Pos {
	return __obf_573ad7930474241c.RenamePos
}

func (__obf_573ad7930474241c *AlterTableRenameColumn) End() Pos {
	return __obf_573ad7930474241c.NewColumnName.End()
}

func (__obf_573ad7930474241c *AlterTableRenameColumn) AlterType() string {
	return "RENAME_COLUMN"
}

func (__obf_573ad7930474241c *AlterTableRenameColumn) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("RENAME COLUMN ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.OldColumnName.String())
	__obf_81f411180e00afa5.WriteString(" TO ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.NewColumnName.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableRenameColumn) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.OldColumnName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.NewColumnName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableRenameColumn(__obf_573ad7930474241c)
}

type AlterTableModifyQuery struct {
	ModifyPos    Pos
	StatementEnd Pos
	SelectExpr   *SelectQuery
}

func (__obf_573ad7930474241c *AlterTableModifyQuery) Start() Pos {
	return __obf_573ad7930474241c.ModifyPos
}

func (__obf_573ad7930474241c *AlterTableModifyQuery) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableModifyQuery) AlterType() string {
	return "MODIFY_QUERY"
}

func (__obf_573ad7930474241c *AlterTableModifyQuery) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("MODIFY QUERY ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.SelectExpr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableModifyQuery) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.SelectExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableModifyQuery(__obf_573ad7930474241c)
}

type AlterTableModifyTTL struct {
	ModifyPos    Pos
	StatementEnd Pos
	TTL          *TTLExpr
}

func (__obf_573ad7930474241c *AlterTableModifyTTL) Start() Pos {
	return __obf_573ad7930474241c.ModifyPos
}

func (__obf_573ad7930474241c *AlterTableModifyTTL) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableModifyTTL) AlterType() string {
	return "MODIFY_TTL"
}

func (__obf_573ad7930474241c *AlterTableModifyTTL) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("MODIFY ")
	__obf_81f411180e00afa5.WriteString("TTL ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.TTL.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableModifyTTL) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.TTL.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableModifyTTL(__obf_573ad7930474241c)
}

type AlterTableModifyColumn struct {
	ModifyPos    Pos
	StatementEnd Pos

	IfExists           bool
	Column             *ColumnDef
	RemovePropertyType *RemovePropertyType
}

func (__obf_573ad7930474241c *AlterTableModifyColumn) Start() Pos {
	return __obf_573ad7930474241c.ModifyPos
}

func (__obf_573ad7930474241c *AlterTableModifyColumn) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterTableModifyColumn) AlterType() string {
	return "MODIFY_COLUMN"
}

func (__obf_573ad7930474241c *AlterTableModifyColumn) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("MODIFY COLUMN ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Column.String())
	if __obf_573ad7930474241c.RemovePropertyType != nil {
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.RemovePropertyType.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableModifyColumn) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Column.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_573ad7930474241c.RemovePropertyType != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.RemovePropertyType.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableModifyColumn(__obf_573ad7930474241c)
}

type AlterTableReplacePartition struct {
	ReplacePos Pos
	Partition  *PartitionClause
	Table      *TableIdentifier
}

func (__obf_573ad7930474241c *AlterTableReplacePartition) Start() Pos {
	return __obf_573ad7930474241c.ReplacePos
}

func (__obf_573ad7930474241c *AlterTableReplacePartition) End() Pos {
	return __obf_573ad7930474241c.Table.End()
}

func (__obf_573ad7930474241c *AlterTableReplacePartition) AlterType() string {
	return "REPLACE_PARTITION"
}

func (__obf_573ad7930474241c *AlterTableReplacePartition) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("REPLACE ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Partition.String())
	__obf_81f411180e00afa5.WriteString(" FROM ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Table.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterTableReplacePartition) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAlterTableReplacePartition(__obf_573ad7930474241c)
}

type RemovePropertyType struct {
	RemovePos Pos

	PropertyType Expr
}

func (__obf_573ad7930474241c *RemovePropertyType) Start() Pos {
	return __obf_573ad7930474241c.RemovePos
}

func (__obf_573ad7930474241c *RemovePropertyType) End() Pos {
	return __obf_573ad7930474241c.PropertyType.End()
}

func (__obf_573ad7930474241c *RemovePropertyType) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(" REMOVE ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.PropertyType.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *RemovePropertyType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.PropertyType.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitRemovePropertyType(__obf_573ad7930474241c)
}

type TableIndex struct {
	IndexPos Pos

	Name        *NestedIdentifier
	ColumnExpr  *ColumnExpr
	ColumnType  Expr
	Granularity *NumberLiteral
}

func (__obf_573ad7930474241c *TableIndex) Start() Pos {
	return __obf_573ad7930474241c.IndexPos
}

func (__obf_573ad7930474241c *TableIndex) End() Pos {
	return __obf_573ad7930474241c.Granularity.End()
}

func (__obf_573ad7930474241c *TableIndex) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("INDEX")
	if __obf_573ad7930474241c.Name != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Name.String())
	}
	if __obf_573ad7930474241c.ColumnExpr != nil {
		if _, __obf_67c6590942e60f75 := __obf_573ad7930474241c.ColumnExpr.Expr.(*Ident); __obf_67c6590942e60f75 {
			__obf_81f411180e00afa5.WriteByte(' ')
		}
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ColumnExpr.String())
	}
	if __obf_573ad7930474241c.ColumnType != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString("TYPE")
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.ColumnType.String())
	}
	if __obf_573ad7930474241c.Granularity != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString("GRANULARITY")
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Granularity.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *TableIndex) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ColumnExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.ColumnType.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Granularity.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTableIndex(__obf_573ad7930474241c)
}

type Ident struct {
	Name                   string
	QuoteType              int
	__obf_90a4bf0f7d565865 Pos
	__obf_4806eb5085216a49 Pos
}

func (__obf_24e20f5c1f551690 *Ident) Start() Pos {
	return __obf_24e20f5c1f551690.__obf_90a4bf0f7d565865
}

func (__obf_24e20f5c1f551690 *Ident) End() Pos {
	return __obf_24e20f5c1f551690.__obf_4806eb5085216a49
}

func (__obf_24e20f5c1f551690 *Ident) String() string {
	switch __obf_24e20f5c1f551690.QuoteType {
	case BackTicks:
		return "`" + __obf_24e20f5c1f551690.Name + "`"
	case DoubleQuote:
		return `"` + __obf_24e20f5c1f551690.Name + `"`
	}
	return __obf_24e20f5c1f551690.Name
}

func (__obf_24e20f5c1f551690 *Ident) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_24e20f5c1f551690)
	defer __obf_df30fd40f64e3df6.Leave(__obf_24e20f5c1f551690)
	return __obf_df30fd40f64e3df6.VisitIdent(__obf_24e20f5c1f551690)
}

type UUID struct {
	Value *StringLiteral
}

func (__obf_7b2e15a5ad03d9bd *UUID) Start() Pos {
	return __obf_7b2e15a5ad03d9bd.Value.LiteralPos
}

func (__obf_7b2e15a5ad03d9bd *UUID) End() Pos {
	return __obf_7b2e15a5ad03d9bd.Value.LiteralEnd
}

func (__obf_7b2e15a5ad03d9bd *UUID) String() string {
	return "UUID " + __obf_7b2e15a5ad03d9bd.Value.String()
}

func (__obf_7b2e15a5ad03d9bd *UUID) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_7b2e15a5ad03d9bd)
	defer __obf_df30fd40f64e3df6.Leave(__obf_7b2e15a5ad03d9bd)
	return __obf_df30fd40f64e3df6.VisitUUID(__obf_7b2e15a5ad03d9bd)
}

type CreateDatabase struct {
	CreatePos    Pos // position of CREATE keyword
	StatementEnd Pos
	Name         Expr
	IfNotExists  bool // true if 'IF NOT EXISTS' is specified
	OnCluster    *ClusterClause
	Engine       *EngineExpr
	Comment      *StringLiteral
}

func (__obf_aa8130793a1a40bc *CreateDatabase) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateDatabase) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateDatabase) Type() string {
	return "DATABASE"
}

func (__obf_aa8130793a1a40bc *CreateDatabase) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE DATABASE ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnCluster.String())
	}
	if __obf_aa8130793a1a40bc.Engine != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Engine.String())
	}
	if __obf_aa8130793a1a40bc.Comment != nil {
		__obf_81f411180e00afa5.WriteString(" COMMENT ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Comment.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateDatabase) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Engine != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Engine.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateDatabase(__obf_aa8130793a1a40bc)
}

type TableOption struct {
	OptionPos Pos
	Name      *Ident
	Value     Expr
	HasEquals bool
}

func (__obf_53d0a43f0057ca12 *TableOption) Start() Pos {
	return __obf_53d0a43f0057ca12.OptionPos
}

func (__obf_53d0a43f0057ca12 *TableOption) End() Pos {
	if __obf_53d0a43f0057ca12.Value != nil {
		return __obf_53d0a43f0057ca12.Value.End()
	}
	return __obf_53d0a43f0057ca12.Name.End()
}

func (__obf_53d0a43f0057ca12 *TableOption) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_53d0a43f0057ca12.Name != nil {
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Name.String())
	}
	if __obf_53d0a43f0057ca12.Value != nil {
		if __obf_53d0a43f0057ca12.HasEquals {
			__obf_81f411180e00afa5.WriteString(" = ")
		} else {
			__obf_81f411180e00afa5.WriteString(" ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Value.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TableOption) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_53d0a43f0057ca12.Value != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Value.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTableOption(__obf_53d0a43f0057ca12)
}

type CreateTable struct {
	CreatePos    Pos // position of CREATE|ATTACH keyword
	StatementEnd Pos
	OrReplace    bool
	Identifier   *TableIdentifier
	IfNotExists  bool
	UUID         *UUID
	OnCluster    *ClusterClause
	TableSchema  *SchemaClause
	SubQuery     *SubQuery
	HasTemporary bool
	TableOptions []*TableOption
}

func (__obf_aa8130793a1a40bc *CreateTable) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateTable) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateTable) Type() string {
	return "CREATE TABLE"
}

func (__obf_aa8130793a1a40bc *CreateTable) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE")
	if __obf_aa8130793a1a40bc.OrReplace {
		__obf_81f411180e00afa5.WriteString(" OR REPLACE")
	}
	if __obf_aa8130793a1a40bc.HasTemporary {
		__obf_81f411180e00afa5.WriteString(" TEMPORARY")
	}
	__obf_81f411180e00afa5.WriteString(" TABLE ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	if __obf_aa8130793a1a40bc.Identifier != nil {
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Identifier.String())
	}
	if __obf_aa8130793a1a40bc.UUID != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.UUID.String())
	}
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnCluster.String())
	}
	if __obf_aa8130793a1a40bc.TableSchema != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.TableSchema.String())
	}
	for _, __obf_a55d358c6c1f429e := range __obf_aa8130793a1a40bc.TableOptions {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_a55d358c6c1f429e.String())
	}
	if __obf_aa8130793a1a40bc.SubQuery != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.SubQuery.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateTable) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Identifier.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.UUID != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.UUID.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.TableSchema != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.TableSchema.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_a55d358c6c1f429e := range __obf_aa8130793a1a40bc.TableOptions {
		if __obf_f9df8023208e8f14 := __obf_a55d358c6c1f429e.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.SubQuery != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.SubQuery.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateTable(__obf_aa8130793a1a40bc)
}

func (__obf_aa8130793a1a40bc *CreateTable) GetComment() string {
	__obf_3f24e14dec29a69e := __obf_aa8130793a1a40bc.TableOptions
	for _, __obf_fb0bdfb74e31212e := range __obf_3f24e14dec29a69e {
		if __obf_fb0bdfb74e31212e.Name.Name == "COMMENT" {
			if __obf_3bdd004960a2722d, __obf_67c6590942e60f75 := __obf_fb0bdfb74e31212e.Value.(*StringLiteral); __obf_67c6590942e60f75 {
				return __obf_3bdd004960a2722d.Literal
			}
		}
	}
	return ""
}

type CreateMaterializedView struct {
	CreatePos    Pos // position of CREATE|ATTACH keyword
	StatementEnd Pos
	Name         *TableIdentifier
	IfNotExists  bool
	OnCluster    *ClusterClause
	Refresh      *RefreshExpr
	RandomizeFor *IntervalExpr
	DependsOn    []*TableIdentifier
	Settings     *SettingsClause
	HasAppend    bool
	Engine       *EngineExpr
	HasEmpty     bool
	Destination  *DestinationClause
	SubQuery     *SubQuery
	Populate     bool
	Comment      *StringLiteral
	Definer      *Ident
	SQLSecurity  string
}

func (__obf_aa8130793a1a40bc *CreateMaterializedView) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateMaterializedView) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateMaterializedView) Type() string {
	return "MATERIALIZED_VIEW"
}

func (__obf_aa8130793a1a40bc *CreateMaterializedView) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE MATERIALIZED VIEW ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnCluster.String())
	}
	if __obf_aa8130793a1a40bc.Refresh != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Refresh.String())
	}
	if __obf_aa8130793a1a40bc.RandomizeFor != nil {
		__obf_81f411180e00afa5.WriteString(" RANDOMIZE FOR ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.RandomizeFor.String())
	}
	if __obf_aa8130793a1a40bc.DependsOn != nil {
		__obf_81f411180e00afa5.WriteString(" DEPENDS ON ")
		for __obf_24e20f5c1f551690, __obf_c6b9ba0afa1168b0 := range __obf_aa8130793a1a40bc.DependsOn {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_c6b9ba0afa1168b0.String())
		}
	}
	if __obf_aa8130793a1a40bc.Settings != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Settings.String())
	}
	if __obf_aa8130793a1a40bc.HasAppend {
		__obf_81f411180e00afa5.WriteString(" APPEND")
	}
	if __obf_aa8130793a1a40bc.Engine != nil {
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Engine.String())
	}
	if __obf_aa8130793a1a40bc.Destination != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Destination.String())
		if __obf_aa8130793a1a40bc.Destination.TableSchema != nil {
			__obf_81f411180e00afa5.WriteString(" ")
			__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Destination.TableSchema.String())
		}
	}
	if __obf_aa8130793a1a40bc.HasEmpty {
		__obf_81f411180e00afa5.WriteString(" EMPTY")
	}
	if __obf_aa8130793a1a40bc.Definer != nil {
		__obf_81f411180e00afa5.WriteString(" DEFINER = ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Definer.String())
	}
	if __obf_aa8130793a1a40bc.SQLSecurity != "" {
		__obf_81f411180e00afa5.WriteString(" SQL SECURITY ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.SQLSecurity)
	}
	if __obf_aa8130793a1a40bc.Populate {
		__obf_81f411180e00afa5.WriteString(" POPULATE")
	}
	if __obf_aa8130793a1a40bc.SubQuery != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.SubQuery.String())
	}
	if __obf_aa8130793a1a40bc.Comment != nil {
		__obf_81f411180e00afa5.WriteString(" COMMENT ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Comment.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateMaterializedView) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Refresh != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Refresh.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.RandomizeFor != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.RandomizeFor.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.DependsOn != nil {
		for _, __obf_c6b9ba0afa1168b0 := range __obf_aa8130793a1a40bc.DependsOn {
			if __obf_f9df8023208e8f14 := __obf_c6b9ba0afa1168b0.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
		}
	}
	if __obf_aa8130793a1a40bc.Settings != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Settings.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Engine != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Engine.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Destination != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Destination.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
		if __obf_aa8130793a1a40bc.Destination.TableSchema != nil {
			if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Destination.TableSchema.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
		}
	}
	if __obf_aa8130793a1a40bc.SubQuery != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.SubQuery.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Definer != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Definer.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Comment != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Comment.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateMaterializedView(__obf_aa8130793a1a40bc)
}

type CreateView struct {
	CreatePos    Pos // position of CREATE|ATTACH keyword
	StatementEnd Pos
	OrReplace    bool
	Name         *TableIdentifier
	IfNotExists  bool
	UUID         *UUID
	OnCluster    *ClusterClause
	TableSchema  *SchemaClause
	SubQuery     *SubQuery
}

func (__obf_aa8130793a1a40bc *CreateView) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateView) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateView) Type() string {
	return "VIEW"
}

func (__obf_aa8130793a1a40bc *CreateView) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE")
	if __obf_aa8130793a1a40bc.OrReplace {
		__obf_81f411180e00afa5.WriteString(" OR REPLACE")
	}
	__obf_81f411180e00afa5.WriteString(" VIEW ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())
	if __obf_aa8130793a1a40bc.UUID != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.UUID.String())
	}

	if __obf_aa8130793a1a40bc.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnCluster.String())
	}

	if __obf_aa8130793a1a40bc.TableSchema != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.TableSchema.String())
	}

	if __obf_aa8130793a1a40bc.SubQuery != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.SubQuery.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateView) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.UUID != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.UUID.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.TableSchema != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.TableSchema.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.SubQuery != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.SubQuery.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateView(__obf_aa8130793a1a40bc)
}

type CreateFunction struct {
	CreatePos    Pos
	OrReplace    bool
	IfNotExists  bool
	FunctionName *Ident
	OnCluster    *ClusterClause
	Params       *ParamExprList
	Expr         Expr
}

func (__obf_aa8130793a1a40bc *CreateFunction) Type() string {
	return "FUNCTION"
}

func (__obf_aa8130793a1a40bc *CreateFunction) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateFunction) End() Pos {
	return __obf_aa8130793a1a40bc.Expr.End()
}

func (__obf_aa8130793a1a40bc *CreateFunction) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE")
	if __obf_aa8130793a1a40bc.OrReplace {
		__obf_81f411180e00afa5.WriteString(" OR REPLACE")
	}
	__obf_81f411180e00afa5.WriteString(" FUNCTION ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.FunctionName.String())
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnCluster.String())
	}
	__obf_81f411180e00afa5.WriteString(" AS ")
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Params.String())
	__obf_81f411180e00afa5.WriteString(" -> ")
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateFunction) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.FunctionName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Params.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitCreateFunction(__obf_aa8130793a1a40bc)
}

type RoleName struct {
	Name      Expr
	Scope     *StringLiteral
	OnCluster *ClusterClause
}

func (__obf_43388c257a6fdab3 *RoleName) Start() Pos {
	return __obf_43388c257a6fdab3.Name.Start()
}

func (__obf_43388c257a6fdab3 *RoleName) End() Pos {
	if __obf_43388c257a6fdab3.Scope != nil {
		return __obf_43388c257a6fdab3.Scope.End()
	}
	if __obf_43388c257a6fdab3.OnCluster != nil {
		return __obf_43388c257a6fdab3.OnCluster.End()
	}
	return __obf_43388c257a6fdab3.Name.End()
}

func (__obf_43388c257a6fdab3 *RoleName) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Name.String())
	if __obf_43388c257a6fdab3.Scope != nil {
		__obf_81f411180e00afa5.WriteString("@")
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Scope.String())
	}
	if __obf_43388c257a6fdab3.OnCluster != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.OnCluster.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43388c257a6fdab3 *RoleName) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43388c257a6fdab3)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43388c257a6fdab3)
	if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_43388c257a6fdab3.Scope != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Scope.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_43388c257a6fdab3.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitRoleName(__obf_43388c257a6fdab3)
}

type SettingPair struct {
	Name      *Ident
	Operation TokenKind
	Value     Expr
}

func (__obf_0c5b8095bb1bcae5 *SettingPair) Start() Pos {
	return __obf_0c5b8095bb1bcae5.Name.__obf_90a4bf0f7d565865
}

func (__obf_0c5b8095bb1bcae5 *SettingPair) End() Pos {
	return __obf_0c5b8095bb1bcae5.Value.End()
}

func (__obf_0c5b8095bb1bcae5 *SettingPair) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Name.String())
	if __obf_0c5b8095bb1bcae5.Value != nil {
		if __obf_0c5b8095bb1bcae5.Operation == TokenKindSingleEQ {
			__obf_81f411180e00afa5.WriteString(string(__obf_0c5b8095bb1bcae5.Operation))
		} else {
			__obf_81f411180e00afa5.WriteByte(' ')
		}
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Value.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SettingPair) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_0c5b8095bb1bcae5.Value != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Value.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSettingPair(__obf_0c5b8095bb1bcae5)
}

type RoleSetting struct {
	SettingPairs []*SettingPair
	Modifier     *Ident
}

func (__obf_43388c257a6fdab3 *RoleSetting) Start() Pos {
	if len(__obf_43388c257a6fdab3.SettingPairs) > 0 {
		return __obf_43388c257a6fdab3.SettingPairs[0].Start()
	}
	return __obf_43388c257a6fdab3.Modifier.__obf_90a4bf0f7d565865
}

func (__obf_43388c257a6fdab3 *RoleSetting) End() Pos {
	if __obf_43388c257a6fdab3.Modifier != nil {
		return __obf_43388c257a6fdab3.Modifier.__obf_4806eb5085216a49
	}
	return __obf_43388c257a6fdab3.SettingPairs[len(__obf_43388c257a6fdab3.SettingPairs)-1].End()
}

func (__obf_43388c257a6fdab3 *RoleSetting) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	for __obf_24e20f5c1f551690, __obf_2b83ecf125b49843 := range __obf_43388c257a6fdab3.SettingPairs {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(" ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_2b83ecf125b49843.String())
	}
	if __obf_43388c257a6fdab3.Modifier != nil {
		if len(__obf_43388c257a6fdab3.SettingPairs) > 0 {
			__obf_81f411180e00afa5.WriteString(" ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Modifier.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43388c257a6fdab3 *RoleSetting) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43388c257a6fdab3)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43388c257a6fdab3)
	for _, __obf_2b83ecf125b49843 := range __obf_43388c257a6fdab3.SettingPairs {
		if __obf_f9df8023208e8f14 := __obf_2b83ecf125b49843.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_43388c257a6fdab3.Modifier != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Modifier.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitRoleSetting(__obf_43388c257a6fdab3)
}

type CreateRole struct {
	CreatePos         Pos
	StatementEnd      Pos
	IfNotExists       bool
	OrReplace         bool
	RoleNames         []*RoleName
	AccessStorageType *Ident
	Settings          []*RoleSetting
}

func (__obf_aa8130793a1a40bc *CreateRole) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateRole) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateRole) Type() string {
	return "ROLE"
}

func (__obf_aa8130793a1a40bc *CreateRole) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE ROLE ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	if __obf_aa8130793a1a40bc.OrReplace {
		__obf_81f411180e00afa5.WriteString("OR REPLACE ")
	}
	for __obf_24e20f5c1f551690, __obf_9744913fa50280ce := range __obf_aa8130793a1a40bc.RoleNames {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_9744913fa50280ce.String())
	}
	if __obf_aa8130793a1a40bc.AccessStorageType != nil {
		__obf_81f411180e00afa5.WriteString(" IN ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.AccessStorageType.String())
	}
	if len(__obf_aa8130793a1a40bc.Settings) > 0 {
		__obf_81f411180e00afa5.WriteString(" SETTINGS ")
		for __obf_24e20f5c1f551690, __obf_76562e8daa28fdf4 := range __obf_aa8130793a1a40bc.Settings {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_76562e8daa28fdf4.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateRole) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	for _, __obf_9744913fa50280ce := range __obf_aa8130793a1a40bc.RoleNames {
		if __obf_f9df8023208e8f14 := __obf_9744913fa50280ce.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.AccessStorageType != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.AccessStorageType.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_76562e8daa28fdf4 := range __obf_aa8130793a1a40bc.Settings {
		if __obf_f9df8023208e8f14 := __obf_76562e8daa28fdf4.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateRole(__obf_aa8130793a1a40bc)
}

type AuthenticationClause struct {
	AuthPos       Pos
	AuthEnd       Pos
	NotIdentified bool
	AuthType      string // "no_password", "plaintext_password", "sha256_password", etc.
	AuthValue     *StringLiteral
	LdapServer    *StringLiteral
	KerberosRealm *StringLiteral
	IsKerberos    bool
}

func (__obf_573ad7930474241c *AuthenticationClause) Start() Pos {
	return __obf_573ad7930474241c.AuthPos
}

func (__obf_573ad7930474241c *AuthenticationClause) End() Pos {
	return __obf_573ad7930474241c.AuthEnd
}

func (__obf_573ad7930474241c *AuthenticationClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_573ad7930474241c.NotIdentified {
		__obf_81f411180e00afa5.WriteString("NOT IDENTIFIED")
		return __obf_81f411180e00afa5.String()
	}
	__obf_81f411180e00afa5.WriteString("IDENTIFIED")
	if __obf_573ad7930474241c.AuthType != "" {
		__obf_81f411180e00afa5.WriteString(" WITH ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.AuthType)
	}
	if __obf_573ad7930474241c.AuthValue != nil {
		__obf_81f411180e00afa5.WriteString(" BY ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.AuthValue.String())
	}
	if __obf_573ad7930474241c.LdapServer != nil {
		__obf_81f411180e00afa5.WriteString(" WITH ldap SERVER ")
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.LdapServer.String())
	}
	if __obf_573ad7930474241c.IsKerberos {
		__obf_81f411180e00afa5.WriteString(" WITH kerberos")
		if __obf_573ad7930474241c.KerberosRealm != nil && __obf_573ad7930474241c.KerberosRealm.Literal != "" {
			__obf_81f411180e00afa5.WriteString(" REALM ")
			__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.KerberosRealm.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AuthenticationClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_573ad7930474241c.AuthValue != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.AuthValue.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_573ad7930474241c.LdapServer != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.LdapServer.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_573ad7930474241c.KerberosRealm != nil {
		if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.KerberosRealm.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAuthenticationClause(__obf_573ad7930474241c)
}

type HostClause struct {
	HostPos   Pos
	HostEnd   Pos
	HostType  string // "LOCAL", "NAME", "REGEXP", "IP", "LIKE", "ANY", "NONE"
	HostValue *StringLiteral
}

func (__obf_3930747b6a397bfb *HostClause) Start() Pos {
	return __obf_3930747b6a397bfb.HostPos
}

func (__obf_3930747b6a397bfb *HostClause) End() Pos {
	return __obf_3930747b6a397bfb.HostEnd
}

func (__obf_3930747b6a397bfb *HostClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("HOST ")
	__obf_81f411180e00afa5.WriteString(__obf_3930747b6a397bfb.HostType)
	if __obf_3930747b6a397bfb.HostValue != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_3930747b6a397bfb.HostValue.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_3930747b6a397bfb *HostClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_3930747b6a397bfb)
	defer __obf_df30fd40f64e3df6.Leave(__obf_3930747b6a397bfb)
	if __obf_3930747b6a397bfb.HostValue != nil {
		if __obf_f9df8023208e8f14 := __obf_3930747b6a397bfb.HostValue.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitHostClause(__obf_3930747b6a397bfb)
}

type DefaultRoleClause struct {
	DefaultPos Pos
	DefaultEnd Pos
	Roles      []*RoleName
	None       bool
}

func (__obf_f3ed0fa512aa747a *DefaultRoleClause) Start() Pos {
	return __obf_f3ed0fa512aa747a.DefaultPos
}

func (__obf_f3ed0fa512aa747a *DefaultRoleClause) End() Pos {
	return __obf_f3ed0fa512aa747a.DefaultEnd
}

func (__obf_f3ed0fa512aa747a *DefaultRoleClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DEFAULT ROLE ")
	if __obf_f3ed0fa512aa747a.None {
		__obf_81f411180e00afa5.WriteString("NONE")
	} else {
		for __obf_24e20f5c1f551690, __obf_1d493f6f83812da2 := range __obf_f3ed0fa512aa747a.Roles {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_1d493f6f83812da2.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DefaultRoleClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	for _, __obf_1d493f6f83812da2 := range __obf_f3ed0fa512aa747a.Roles {
		if __obf_f9df8023208e8f14 := __obf_1d493f6f83812da2.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitDefaultRoleClause(__obf_f3ed0fa512aa747a)
}

type GranteesClause struct {
	GranteesPos Pos
	GranteesEnd Pos
	Grantees    []*RoleName
	ExceptUsers []*RoleName
	Any         bool
	None        bool
}

func (__obf_cb1f4bf8e9af4594 *GranteesClause) Start() Pos {
	return __obf_cb1f4bf8e9af4594.GranteesPos
}

func (__obf_cb1f4bf8e9af4594 *GranteesClause) End() Pos {
	return __obf_cb1f4bf8e9af4594.GranteesEnd
}

func (__obf_cb1f4bf8e9af4594 *GranteesClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("GRANTEES ")
	if __obf_cb1f4bf8e9af4594.Any {
		__obf_81f411180e00afa5.WriteString("ANY")
	} else if __obf_cb1f4bf8e9af4594.None {
		__obf_81f411180e00afa5.WriteString("NONE")
	} else {
		for __obf_24e20f5c1f551690, __obf_70c7bf2622d282d0 := range __obf_cb1f4bf8e9af4594.Grantees {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_70c7bf2622d282d0.String())
		}
	}
	if len(__obf_cb1f4bf8e9af4594.ExceptUsers) > 0 {
		__obf_81f411180e00afa5.WriteString(" EXCEPT ")
		for __obf_24e20f5c1f551690, __obf_3205f9d8d6217ff1 := range __obf_cb1f4bf8e9af4594.ExceptUsers {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_3205f9d8d6217ff1.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_cb1f4bf8e9af4594 *GranteesClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_cb1f4bf8e9af4594)
	defer __obf_df30fd40f64e3df6.Leave(__obf_cb1f4bf8e9af4594)
	for _, __obf_70c7bf2622d282d0 := range __obf_cb1f4bf8e9af4594.Grantees {
		if __obf_f9df8023208e8f14 := __obf_70c7bf2622d282d0.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_3205f9d8d6217ff1 := range __obf_cb1f4bf8e9af4594.ExceptUsers {
		if __obf_f9df8023208e8f14 := __obf_3205f9d8d6217ff1.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitGranteesClause(__obf_cb1f4bf8e9af4594)
}

type CreateUser struct {
	CreatePos       Pos
	StatementEnd    Pos
	IfNotExists     bool
	OrReplace       bool
	UserNames       []*RoleName
	Authentication  *AuthenticationClause
	Hosts           []*HostClause
	DefaultRole     *DefaultRoleClause
	DefaultDatabase *Ident
	DefaultDbNone   bool
	Grantees        *GranteesClause
	Settings        []*RoleSetting
}

func (__obf_aa8130793a1a40bc *CreateUser) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateUser) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateUser) Type() string {
	return "USER"
}

func (__obf_aa8130793a1a40bc *CreateUser) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE USER ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	if __obf_aa8130793a1a40bc.OrReplace {
		__obf_81f411180e00afa5.WriteString("OR REPLACE ")
	}
	for __obf_24e20f5c1f551690, __obf_4046775064f69168 := range __obf_aa8130793a1a40bc.UserNames {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_4046775064f69168.String())
	}
	if __obf_aa8130793a1a40bc.Authentication != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Authentication.String())
	}
	if len(__obf_aa8130793a1a40bc.Hosts) > 0 {
		__obf_81f411180e00afa5.WriteString(" ")
		for __obf_24e20f5c1f551690, __obf_0d031212502d7424 := range __obf_aa8130793a1a40bc.Hosts {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_0d031212502d7424.String())
		}
	}
	if __obf_aa8130793a1a40bc.DefaultRole != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.DefaultRole.String())
	}
	if __obf_aa8130793a1a40bc.DefaultDatabase != nil {
		__obf_81f411180e00afa5.WriteString(" DEFAULT DATABASE ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.DefaultDatabase.String())
	} else if __obf_aa8130793a1a40bc.DefaultDbNone {
		__obf_81f411180e00afa5.WriteString(" DEFAULT DATABASE NONE")
	}
	if __obf_aa8130793a1a40bc.Grantees != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Grantees.String())
	}
	if len(__obf_aa8130793a1a40bc.Settings) > 0 {
		__obf_81f411180e00afa5.WriteString(" SETTINGS ")
		for __obf_24e20f5c1f551690, __obf_76562e8daa28fdf4 := range __obf_aa8130793a1a40bc.Settings {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_76562e8daa28fdf4.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateUser) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	for _, __obf_4046775064f69168 := range __obf_aa8130793a1a40bc.UserNames {
		if __obf_f9df8023208e8f14 := __obf_4046775064f69168.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Authentication != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Authentication.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_0d031212502d7424 := range __obf_aa8130793a1a40bc.Hosts {
		if __obf_f9df8023208e8f14 := __obf_0d031212502d7424.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.DefaultRole != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.DefaultRole.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.DefaultDatabase != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.DefaultDatabase.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Grantees != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Grantees.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_76562e8daa28fdf4 := range __obf_aa8130793a1a40bc.Settings {
		if __obf_f9df8023208e8f14 := __obf_76562e8daa28fdf4.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateUser(__obf_aa8130793a1a40bc)
}

type AlterRole struct {
	AlterPos        Pos
	StatementEnd    Pos
	IfExists        bool
	RoleRenamePairs []*RoleRenamePair
	Settings        []*RoleSetting
}

func (__obf_573ad7930474241c *AlterRole) Start() Pos {
	return __obf_573ad7930474241c.AlterPos
}

func (__obf_573ad7930474241c *AlterRole) End() Pos {
	return __obf_573ad7930474241c.StatementEnd
}

func (__obf_573ad7930474241c *AlterRole) Type() string {
	return "ROLE"
}

func (__obf_573ad7930474241c *AlterRole) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ALTER ROLE ")
	if __obf_573ad7930474241c.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	for __obf_24e20f5c1f551690, __obf_4e9a6a9342e80a8c := range __obf_573ad7930474241c.RoleRenamePairs {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_4e9a6a9342e80a8c.String())
	}
	if len(__obf_573ad7930474241c.Settings) > 0 {
		__obf_81f411180e00afa5.WriteString(" SETTINGS ")
		for __obf_24e20f5c1f551690, __obf_76562e8daa28fdf4 := range __obf_573ad7930474241c.Settings {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_76562e8daa28fdf4.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AlterRole) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	for _, __obf_4e9a6a9342e80a8c := range __obf_573ad7930474241c.RoleRenamePairs {
		if __obf_f9df8023208e8f14 := __obf_4e9a6a9342e80a8c.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_76562e8daa28fdf4 := range __obf_573ad7930474241c.Settings {
		if __obf_f9df8023208e8f14 := __obf_76562e8daa28fdf4.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitAlterRole(__obf_573ad7930474241c)
}

type RoleRenamePair struct {
	RoleName     *RoleName
	NewName      Expr
	StatementEnd Pos
}

func (__obf_43388c257a6fdab3 *RoleRenamePair) Start() Pos {
	return __obf_43388c257a6fdab3.RoleName.Start()
}

func (__obf_43388c257a6fdab3 *RoleRenamePair) End() Pos {
	return __obf_43388c257a6fdab3.StatementEnd
}

func (__obf_43388c257a6fdab3 *RoleRenamePair) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.RoleName.String())
	if __obf_43388c257a6fdab3.NewName != nil {
		__obf_81f411180e00afa5.WriteString(" RENAME TO ")
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.NewName.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43388c257a6fdab3 *RoleRenamePair) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43388c257a6fdab3)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43388c257a6fdab3)
	if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.RoleName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_43388c257a6fdab3.NewName != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.NewName.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitRoleRenamePair(__obf_43388c257a6fdab3)
}

type DestinationClause struct {
	ToPos           Pos
	TableIdentifier *TableIdentifier
	TableSchema     *SchemaClause
}

func (__obf_f3ed0fa512aa747a *DestinationClause) Start() Pos {
	return __obf_f3ed0fa512aa747a.ToPos
}

func (__obf_f3ed0fa512aa747a *DestinationClause) End() Pos {
	return __obf_f3ed0fa512aa747a.TableIdentifier.End()
}

func (__obf_f3ed0fa512aa747a *DestinationClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("TO ")
	__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.TableIdentifier.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DestinationClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.TableIdentifier.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitDestinationExpr(__obf_f3ed0fa512aa747a)
}

type ConstraintClause struct {
	ConstraintPos Pos
	Constraint    *Ident
	Expr          Expr
}

func (__obf_aa8130793a1a40bc *ConstraintClause) Start() Pos {
	return __obf_aa8130793a1a40bc.ConstraintPos
}

func (__obf_aa8130793a1a40bc *ConstraintClause) End() Pos {
	return __obf_aa8130793a1a40bc.Expr.End()
}

func (__obf_aa8130793a1a40bc *ConstraintClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Constraint.String())
	__obf_81f411180e00afa5.WriteByte(' ')
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ConstraintClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Constraint.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.Expr != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitConstraintClause(__obf_aa8130793a1a40bc)
}

type TableConstraint struct {
	ConstraintPos    Pos
	StatementEnd     Pos
	ConstraintName   *Ident
	Type             string // PRIMARY KEY, UNIQUE, CHECK, FOREIGN KEY
	Columns          []*Ident
	Expr             Expr // For CHECK constraints
	ReferenceTable   *TableIdentifier
	ReferenceColumns []*Ident
	OnDelete         string
	OnUpdate         string
	CheckExpr        Expr
}

func (__obf_aa8130793a1a40bc *TableConstraint) Start() Pos {
	return __obf_aa8130793a1a40bc.ConstraintPos
}

func (__obf_aa8130793a1a40bc *TableConstraint) End() Pos {
	// This is a simplification; a more accurate end would consider all fields.
	if __obf_aa8130793a1a40bc.ReferenceTable != nil {
		return __obf_aa8130793a1a40bc.ReferenceTable.End()
	}
	if len(__obf_aa8130793a1a40bc.Columns) > 0 {
		return __obf_aa8130793a1a40bc.Columns[len(__obf_aa8130793a1a40bc.Columns)-1].End()
	}
	return __obf_aa8130793a1a40bc.ConstraintPos
}

func (__obf_aa8130793a1a40bc *TableConstraint) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_aa8130793a1a40bc.ConstraintName != nil {
		__obf_81f411180e00afa5.WriteString("CONSTRAINT ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.ConstraintName.String())
		__obf_81f411180e00afa5.WriteString(" ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Type)

	if len(__obf_aa8130793a1a40bc.Columns) > 0 {
		__obf_81f411180e00afa5.WriteString(" (")
		for __obf_24e20f5c1f551690, __obf_d961e9765a5b6ace := range __obf_aa8130793a1a40bc.Columns {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_d961e9765a5b6ace.String())
		}
		__obf_81f411180e00afa5.WriteString(")")
	}

	if __obf_aa8130793a1a40bc.ReferenceTable != nil {
		__obf_81f411180e00afa5.WriteString(" REFERENCES ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.ReferenceTable.String())
		if len(__obf_aa8130793a1a40bc.ReferenceColumns) > 0 {
			__obf_81f411180e00afa5.WriteString(" (")
			for __obf_24e20f5c1f551690, __obf_d961e9765a5b6ace := range __obf_aa8130793a1a40bc.ReferenceColumns {
				if __obf_24e20f5c1f551690 > 0 {
					__obf_81f411180e00afa5.WriteString(", ")
				}
				__obf_81f411180e00afa5.WriteString(__obf_d961e9765a5b6ace.String())
			}
			__obf_81f411180e00afa5.WriteString(")")
		}
	}

	if __obf_aa8130793a1a40bc.OnDelete != "" {
		__obf_81f411180e00afa5.WriteString(" ON DELETE ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnDelete)
	}

	if __obf_aa8130793a1a40bc.OnUpdate != "" {
		__obf_81f411180e00afa5.WriteString(" ON UPDATE ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnUpdate)
	}

	if __obf_aa8130793a1a40bc.CheckExpr != nil {
		__obf_81f411180e00afa5.WriteString(" (")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.CheckExpr.String())
		__obf_81f411180e00afa5.WriteString(")")
	}

	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *TableConstraint) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	// Implementation for visitor pattern
	return __obf_df30fd40f64e3df6.VisitTableConstraint(__obf_aa8130793a1a40bc)
}

type NullLiteral struct {
	NullPos Pos
}

func (__obf_ba4ac89e1e016a6c *NullLiteral) Start() Pos {
	return __obf_ba4ac89e1e016a6c.NullPos
}

func (__obf_ba4ac89e1e016a6c *NullLiteral) End() Pos {
	return __obf_ba4ac89e1e016a6c.NullPos + 4
}

func (__obf_ba4ac89e1e016a6c *NullLiteral) String() string {
	return "NULL"
}

func (__obf_ba4ac89e1e016a6c *NullLiteral) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	return __obf_df30fd40f64e3df6.VisitNullLiteral(__obf_ba4ac89e1e016a6c)
}

type NotNullLiteral struct {
	NotPos      Pos
	NullLiteral *NullLiteral
}

func (__obf_ba4ac89e1e016a6c *NotNullLiteral) Start() Pos {
	return __obf_ba4ac89e1e016a6c.NotPos
}

func (__obf_ba4ac89e1e016a6c *NotNullLiteral) End() Pos {
	return __obf_ba4ac89e1e016a6c.NullLiteral.End()
}

func (__obf_ba4ac89e1e016a6c *NotNullLiteral) String() string {
	return "NOT NULL"
}

func (__obf_ba4ac89e1e016a6c *NotNullLiteral) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.NullLiteral.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitNotNullLiteral(__obf_ba4ac89e1e016a6c)
}

type NestedIdentifier struct {
	Ident    *Ident
	DotIdent *Ident
}

func (__obf_ba4ac89e1e016a6c *NestedIdentifier) Start() Pos {
	return __obf_ba4ac89e1e016a6c.Ident.Start()
}

func (__obf_ba4ac89e1e016a6c *NestedIdentifier) End() Pos {
	if __obf_ba4ac89e1e016a6c.DotIdent != nil {
		return __obf_ba4ac89e1e016a6c.DotIdent.End()
	}
	return __obf_ba4ac89e1e016a6c.Ident.End()
}

func (__obf_ba4ac89e1e016a6c *NestedIdentifier) String() string {
	if __obf_ba4ac89e1e016a6c.DotIdent != nil {
		return __obf_ba4ac89e1e016a6c.Ident.String() + "." + __obf_ba4ac89e1e016a6c.DotIdent.String()
	}
	return __obf_ba4ac89e1e016a6c.Ident.String()
}

func (__obf_ba4ac89e1e016a6c *NestedIdentifier) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Ident.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_ba4ac89e1e016a6c.DotIdent != nil {
		if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.DotIdent.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitNestedIdentifier(__obf_ba4ac89e1e016a6c)
}

type ColumnIdentifier struct {
	Schema *Ident
	Table  *Ident
	Column *Ident
}

func (__obf_aa8130793a1a40bc *ColumnIdentifier) Start() Pos {
	if __obf_aa8130793a1a40bc.Schema != nil {
		return __obf_aa8130793a1a40bc.Schema.__obf_90a4bf0f7d565865
	} else if __obf_aa8130793a1a40bc.Table != nil {
		return __obf_aa8130793a1a40bc.Table.__obf_90a4bf0f7d565865
	} else {
		return __obf_aa8130793a1a40bc.Column.__obf_90a4bf0f7d565865
	}
}

func (__obf_aa8130793a1a40bc *ColumnIdentifier) End() Pos {
	return __obf_aa8130793a1a40bc.Column.__obf_4806eb5085216a49
}

func (__obf_aa8130793a1a40bc *ColumnIdentifier) String() string {
	if __obf_aa8130793a1a40bc.Schema != nil {
		return __obf_aa8130793a1a40bc.Schema.String() + "." + __obf_aa8130793a1a40bc.Table.String() + "." + __obf_aa8130793a1a40bc.Column.String()
	} else if __obf_aa8130793a1a40bc.Table != nil {
		return __obf_aa8130793a1a40bc.Table.String() + "." + __obf_aa8130793a1a40bc.Column.String()
	} else {
		return __obf_aa8130793a1a40bc.Column.String()
	}
}

func (__obf_aa8130793a1a40bc *ColumnIdentifier) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_aa8130793a1a40bc.Schema != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Schema.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Table != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Column.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitColumnIdentifier(__obf_aa8130793a1a40bc)
}

type TableIdentifier struct {
	Schema *Ident
	Table  *Ident
}

func (__obf_53d0a43f0057ca12 *TableIdentifier) Start() Pos {
	if __obf_53d0a43f0057ca12.Schema != nil {
		return __obf_53d0a43f0057ca12.Schema.Start()
	}
	return __obf_53d0a43f0057ca12.Table.Start()
}

func (__obf_53d0a43f0057ca12 *TableIdentifier) End() Pos {
	return __obf_53d0a43f0057ca12.Table.End()
}

func (__obf_53d0a43f0057ca12 *TableIdentifier) String() string {
	if __obf_53d0a43f0057ca12.Schema != nil {
		return __obf_53d0a43f0057ca12.Schema.String() + "." + __obf_53d0a43f0057ca12.Table.String()
	}
	return __obf_53d0a43f0057ca12.Table.String()
}

func (__obf_53d0a43f0057ca12 *TableIdentifier) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_53d0a43f0057ca12.Schema != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Schema.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTableIdentifier(__obf_53d0a43f0057ca12)
}

type SchemaClause struct {
	__obf_90a4bf0f7d565865 Pos
	__obf_4806eb5085216a49 Pos
	Columns                []Expr
	AliasTable             *TableIdentifier
	TableFunction          *TableFunctionExpr
}

func (__obf_53d0a43f0057ca12 *SchemaClause) Start() Pos {
	return __obf_53d0a43f0057ca12.__obf_90a4bf0f7d565865
}

func (__obf_53d0a43f0057ca12 *SchemaClause) End() Pos {
	return __obf_53d0a43f0057ca12.__obf_4806eb5085216a49
}

func (__obf_53d0a43f0057ca12 *SchemaClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if len(__obf_53d0a43f0057ca12.Columns) > 0 {
		__obf_81f411180e00afa5.WriteString("(")
		for __obf_24e20f5c1f551690, __obf_45b9c150b55fd597 := range __obf_53d0a43f0057ca12.Columns {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_45b9c150b55fd597.String())
		}
		__obf_81f411180e00afa5.WriteByte(')')
	}
	if __obf_53d0a43f0057ca12.AliasTable != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.AliasTable.String())
	}
	if __obf_53d0a43f0057ca12.TableFunction != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.TableFunction.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *SchemaClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	for _, __obf_45b9c150b55fd597 := range __obf_53d0a43f0057ca12.Columns {
		if __obf_f9df8023208e8f14 := __obf_45b9c150b55fd597.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_53d0a43f0057ca12.AliasTable != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.AliasTable.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_53d0a43f0057ca12.TableFunction != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.TableFunction.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTableSchemaExpr(__obf_53d0a43f0057ca12)
}

type TableArgListExpr struct {
	LeftParenPos  Pos
	RightParenPos Pos
	Args          []Expr
}

func (__obf_53d0a43f0057ca12 *TableArgListExpr) Start() Pos {
	return __obf_53d0a43f0057ca12.LeftParenPos
}

func (__obf_53d0a43f0057ca12 *TableArgListExpr) End() Pos {
	return __obf_53d0a43f0057ca12.RightParenPos
}

func (__obf_53d0a43f0057ca12 *TableArgListExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_cb8e9874965fe20f := range __obf_53d0a43f0057ca12.Args {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_cb8e9874965fe20f.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TableArgListExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	for _, __obf_cb8e9874965fe20f := range __obf_53d0a43f0057ca12.Args {
		if __obf_f9df8023208e8f14 := __obf_cb8e9874965fe20f.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTableArgListExpr(__obf_53d0a43f0057ca12)
}

type TableFunctionExpr struct {
	Name Expr
	Args *TableArgListExpr
}

func (__obf_53d0a43f0057ca12 *TableFunctionExpr) Start() Pos {
	return __obf_53d0a43f0057ca12.Name.Start()
}

func (__obf_53d0a43f0057ca12 *TableFunctionExpr) End() Pos {
	return __obf_53d0a43f0057ca12.Args.End()
}

func (__obf_53d0a43f0057ca12 *TableFunctionExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Name.String())
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Args.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TableFunctionExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Args.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTableFunctionExpr(__obf_53d0a43f0057ca12)
}

type ClusterClause struct {
	OnPos Pos
	Expr  Expr
}

func (__obf_c9a698edfa647e78 *ClusterClause) Start() Pos {
	return __obf_c9a698edfa647e78.OnPos
}

func (__obf_c9a698edfa647e78 *ClusterClause) End() Pos {
	return __obf_c9a698edfa647e78.Expr.End()
}

func (__obf_c9a698edfa647e78 *ClusterClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ON CLUSTER ")
	__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_c9a698edfa647e78 *ClusterClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitOnClusterExpr(__obf_c9a698edfa647e78)
}

type PartitionClause struct {
	PartitionPos Pos
	Expr         Expr
	ID           *StringLiteral
	All          bool
}

func (__obf_6c08726dd835665f *PartitionClause) Start() Pos {
	return __obf_6c08726dd835665f.PartitionPos
}

func (__obf_6c08726dd835665f *PartitionClause) End() Pos {
	if __obf_6c08726dd835665f.ID != nil {
		return __obf_6c08726dd835665f.ID.LiteralEnd
	}
	return __obf_6c08726dd835665f.Expr.End()
}

func (__obf_6c08726dd835665f *PartitionClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("PARTITION ")
	if __obf_6c08726dd835665f.ID != nil {
		__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.ID.String())
	} else if __obf_6c08726dd835665f.All {
		__obf_81f411180e00afa5.WriteString("ALL")
	} else {
		__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.Expr.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *PartitionClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	if __obf_6c08726dd835665f.Expr != nil {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_6c08726dd835665f.ID != nil {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.ID.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitPartitionExpr(__obf_6c08726dd835665f)
}

type PartitionByClause struct {
	PartitionPos Pos
	Expr         Expr
}

func (__obf_6c08726dd835665f *PartitionByClause) Start() Pos {
	return __obf_6c08726dd835665f.PartitionPos
}

func (__obf_6c08726dd835665f *PartitionByClause) End() Pos {
	return __obf_6c08726dd835665f.Expr.End()
}

func (__obf_6c08726dd835665f *PartitionByClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("PARTITION BY ")
	__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *PartitionByClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitPartitionByExpr(__obf_6c08726dd835665f)
}

type PrimaryKeyClause struct {
	PrimaryPos Pos
	Expr       Expr
}

func (__obf_6c08726dd835665f *PrimaryKeyClause) Start() Pos {
	return __obf_6c08726dd835665f.PrimaryPos
}

func (__obf_6c08726dd835665f *PrimaryKeyClause) End() Pos {
	return __obf_6c08726dd835665f.Expr.End()
}

func (__obf_6c08726dd835665f *PrimaryKeyClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("PRIMARY KEY ")
	__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *PrimaryKeyClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitPrimaryKeyExpr(__obf_6c08726dd835665f)
}

type SampleByClause struct {
	SamplePos Pos
	Expr      Expr
}

func (__obf_0c5b8095bb1bcae5 *SampleByClause) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SamplePos
}

func (__obf_0c5b8095bb1bcae5 *SampleByClause) End() Pos {
	return __obf_0c5b8095bb1bcae5.Expr.End()
}

func (__obf_0c5b8095bb1bcae5 *SampleByClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("SAMPLE BY ")
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SampleByClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitSampleByExpr(__obf_0c5b8095bb1bcae5)
}

type TTLPolicyRuleAction struct {
	ActionPos Pos
	ActionEnd Pos
	Action    string
	Codec     *CompressionCodec
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRuleAction) Start() Pos {
	return __obf_53d0a43f0057ca12.ActionPos
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRuleAction) End() Pos {
	if __obf_53d0a43f0057ca12.Codec != nil {
		return __obf_53d0a43f0057ca12.Codec.End()
	}
	return __obf_53d0a43f0057ca12.ActionEnd
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRuleAction) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Action)
	if __obf_53d0a43f0057ca12.Codec != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Codec.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRuleAction) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_53d0a43f0057ca12.Codec != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Codec.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTTLPolicyItemAction(__obf_53d0a43f0057ca12)
}

type RefreshExpr struct {
	RefreshPos Pos
	Frequency  string // EVERY|AFTER
	Interval   *IntervalExpr
	Offset     *IntervalExpr
}

func (__obf_43388c257a6fdab3 *RefreshExpr) Start() Pos {
	return __obf_43388c257a6fdab3.RefreshPos
}

func (__obf_43388c257a6fdab3 *RefreshExpr) End() Pos {
	if __obf_43388c257a6fdab3.Offset != nil {
		return __obf_43388c257a6fdab3.Offset.End()
	}
	return __obf_43388c257a6fdab3.Interval.End()
}

func (__obf_43388c257a6fdab3 *RefreshExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("REFRESH ")
	__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Frequency)
	if __obf_43388c257a6fdab3.Interval != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Interval.String())
	}
	if __obf_43388c257a6fdab3.Offset != nil {
		__obf_81f411180e00afa5.WriteString(" OFFSET ")
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Offset.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43388c257a6fdab3 *RefreshExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43388c257a6fdab3)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43388c257a6fdab3)
	if __obf_43388c257a6fdab3.Interval != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Interval.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_43388c257a6fdab3.Offset != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Offset.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitRefreshExpr(__obf_43388c257a6fdab3)
}

type TTLPolicyRule struct {
	RulePos  Pos
	ToVolume *StringLiteral
	ToDisk   *StringLiteral
	Action   *TTLPolicyRuleAction
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRule) Start() Pos {
	return __obf_53d0a43f0057ca12.RulePos
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRule) End() Pos {
	if __obf_53d0a43f0057ca12.Action != nil {
		return __obf_53d0a43f0057ca12.Action.End()
	}
	if __obf_53d0a43f0057ca12.ToDisk != nil {
		return __obf_53d0a43f0057ca12.ToDisk.LiteralEnd
	}
	return __obf_53d0a43f0057ca12.ToVolume.LiteralEnd
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRule) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_53d0a43f0057ca12.ToVolume != nil {
		__obf_81f411180e00afa5.WriteString("TO VOLUME ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.ToVolume.String())
	} else if __obf_53d0a43f0057ca12.ToDisk != nil {
		__obf_81f411180e00afa5.WriteString("TO DISK ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.ToDisk.String())
	} else if __obf_53d0a43f0057ca12.Action != nil {
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Action.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TTLPolicyRule) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_53d0a43f0057ca12.ToVolume != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.ToVolume.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_53d0a43f0057ca12.ToDisk != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.ToDisk.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTTLPolicyRule(__obf_53d0a43f0057ca12)
}

type TTLPolicy struct {
	Item    *TTLPolicyRule
	Where   *WhereClause
	GroupBy *GroupByClause
}

func (__obf_53d0a43f0057ca12 *TTLPolicy) Start() Pos {
	if __obf_53d0a43f0057ca12.Item != nil {
		return __obf_53d0a43f0057ca12.Item.Start()
	}
	if __obf_53d0a43f0057ca12.Where != nil {
		return __obf_53d0a43f0057ca12.Where.Start()
	}
	return __obf_53d0a43f0057ca12.GroupBy.Start()
}

func (__obf_53d0a43f0057ca12 *TTLPolicy) End() Pos {
	if __obf_53d0a43f0057ca12.GroupBy != nil {
		return __obf_53d0a43f0057ca12.GroupBy.End()
	}
	if __obf_53d0a43f0057ca12.Where != nil {
		return __obf_53d0a43f0057ca12.Where.End()
	}
	return __obf_53d0a43f0057ca12.Item.End()
}

func (__obf_53d0a43f0057ca12 *TTLPolicy) String() string {
	var __obf_81f411180e00afa5 strings.Builder

	if __obf_53d0a43f0057ca12.Item != nil {
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Item.String())
	}
	if __obf_53d0a43f0057ca12.Where != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Where.String())
	}
	if __obf_53d0a43f0057ca12.GroupBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.GroupBy.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TTLPolicy) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_53d0a43f0057ca12.Item != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Item.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_53d0a43f0057ca12.Where != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Where.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_53d0a43f0057ca12.GroupBy != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.GroupBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTTLPolicy(__obf_53d0a43f0057ca12)
}

type TTLExpr struct {
	TTLPos Pos
	Expr   Expr
	Policy *TTLPolicy
}

func (__obf_53d0a43f0057ca12 *TTLExpr) Start() Pos {
	return __obf_53d0a43f0057ca12.TTLPos
}

func (__obf_53d0a43f0057ca12 *TTLExpr) End() Pos {
	return __obf_53d0a43f0057ca12.Expr.End()
}

func (__obf_53d0a43f0057ca12 *TTLExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Expr.String())
	if __obf_53d0a43f0057ca12.Policy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Policy.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TTLExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_53d0a43f0057ca12.Policy != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Policy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTTLExpr(__obf_53d0a43f0057ca12)
}

type TTLClause struct {
	TTLPos  Pos
	ListEnd Pos
	Items   []*TTLExpr
}

func (__obf_53d0a43f0057ca12 *TTLClause) Start() Pos {
	return __obf_53d0a43f0057ca12.TTLPos
}

func (__obf_53d0a43f0057ca12 *TTLClause) End() Pos {
	return __obf_53d0a43f0057ca12.ListEnd
}

func (__obf_53d0a43f0057ca12 *TTLClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("TTL ")
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_53d0a43f0057ca12.Items {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TTLClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	for _, __obf_38c6c44eb0a21d0d := range __obf_53d0a43f0057ca12.Items {
		if __obf_f9df8023208e8f14 := __obf_38c6c44eb0a21d0d.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTTLExprList(__obf_53d0a43f0057ca12)
}

type OrderExpr struct {
	OrderPos  Pos
	Expr      Expr
	Alias     *Ident
	Direction OrderDirection
}

func (__obf_c9a698edfa647e78 *OrderExpr) Start() Pos {
	return __obf_c9a698edfa647e78.OrderPos
}

func (__obf_c9a698edfa647e78 *OrderExpr) End() Pos {
	if __obf_c9a698edfa647e78.Alias != nil {
		return __obf_c9a698edfa647e78.Alias.End()
	}
	return __obf_c9a698edfa647e78.Expr.End()
}

func (__obf_c9a698edfa647e78 *OrderExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Expr.String())
	if __obf_c9a698edfa647e78.Alias != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Alias.String())
	}
	if __obf_c9a698edfa647e78.Direction != OrderDirectionNone {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(string(__obf_c9a698edfa647e78.Direction))
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_c9a698edfa647e78 *OrderExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_c9a698edfa647e78.Alias != nil {
		if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Alias.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitOrderByExpr(__obf_c9a698edfa647e78)
}

type OrderByClause struct {
	OrderPos Pos
	ListEnd  Pos
	Items    []Expr
}

func (__obf_c9a698edfa647e78 *OrderByClause) Start() Pos {
	return __obf_c9a698edfa647e78.OrderPos
}

func (__obf_c9a698edfa647e78 *OrderByClause) End() Pos {
	return __obf_c9a698edfa647e78.ListEnd
}

func (__obf_c9a698edfa647e78 *OrderByClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ORDER BY ")
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_c9a698edfa647e78.Items {
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
		if __obf_24e20f5c1f551690 != len(__obf_c9a698edfa647e78.Items)-1 {
			__obf_81f411180e00afa5.WriteByte(',')
			__obf_81f411180e00afa5.WriteByte(' ')
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_c9a698edfa647e78 *OrderByClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	for _, __obf_38c6c44eb0a21d0d := range __obf_c9a698edfa647e78.Items {
		if __obf_f9df8023208e8f14 := __obf_38c6c44eb0a21d0d.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitOrderByListExpr(__obf_c9a698edfa647e78)
}

type SettingExprList struct {
	SettingsPos Pos
	Name        *Ident
	Expr        Expr
}

func (__obf_0c5b8095bb1bcae5 *SettingExprList) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SettingsPos
}

func (__obf_0c5b8095bb1bcae5 *SettingExprList) End() Pos {
	return __obf_0c5b8095bb1bcae5.Expr.End()
}

func (__obf_0c5b8095bb1bcae5 *SettingExprList) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Name.String())
	__obf_81f411180e00afa5.WriteByte('=')
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SettingExprList) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitSettingsExpr(__obf_0c5b8095bb1bcae5)
}

type SettingsClause struct {
	SettingsPos Pos
	ListEnd     Pos
	Items       []*SettingExprList
}

func (__obf_0c5b8095bb1bcae5 *SettingsClause) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SettingsPos
}

func (__obf_0c5b8095bb1bcae5 *SettingsClause) End() Pos {
	return __obf_0c5b8095bb1bcae5.ListEnd
}

func (__obf_0c5b8095bb1bcae5 *SettingsClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("SETTINGS ")
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_0c5b8095bb1bcae5.Items {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SettingsClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	for _, __obf_38c6c44eb0a21d0d := range __obf_0c5b8095bb1bcae5.Items {
		if __obf_f9df8023208e8f14 := __obf_38c6c44eb0a21d0d.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSettingsExprList(__obf_0c5b8095bb1bcae5)
}

type ParamExprList struct {
	LeftParenPos  Pos
	RightParenPos Pos
	Items         *ColumnExprList
	ColumnArgList *ColumnArgList
}

func (__obf_b3276d904e6fa4bf *ParamExprList) Start() Pos {
	return __obf_b3276d904e6fa4bf.LeftParenPos
}

func (__obf_b3276d904e6fa4bf *ParamExprList) End() Pos {
	return __obf_b3276d904e6fa4bf.RightParenPos
}

func (__obf_b3276d904e6fa4bf *ParamExprList) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("(")
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Items.String())
	__obf_81f411180e00afa5.WriteString(")")
	if __obf_b3276d904e6fa4bf.ColumnArgList != nil {
		__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.ColumnArgList.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_b3276d904e6fa4bf *ParamExprList) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Items.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_b3276d904e6fa4bf.ColumnArgList != nil {
		if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.ColumnArgList.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitParamExprList(__obf_b3276d904e6fa4bf)
}

type KeyValue struct {
	Key   StringLiteral
	Value Expr
}

type MapLiteral struct {
	LBracePos Pos
	RBracePos Pos
	KeyValues []KeyValue
}

func (__obf_262e7b6fc564b6bc *MapLiteral) Start() Pos {
	return __obf_262e7b6fc564b6bc.LBracePos
}

func (__obf_262e7b6fc564b6bc *MapLiteral) End() Pos {
	return __obf_262e7b6fc564b6bc.RBracePos
}

func (__obf_262e7b6fc564b6bc *MapLiteral) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("{")

	for __obf_24e20f5c1f551690, __obf_50a706eded5ff2cb := range __obf_262e7b6fc564b6bc.KeyValues {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_50a706eded5ff2cb.Key.String())
		__obf_81f411180e00afa5.WriteString(": ")
		__obf_81f411180e00afa5.WriteString(__obf_50a706eded5ff2cb.Value.String())
	}
	__obf_81f411180e00afa5.WriteString("}")
	return __obf_81f411180e00afa5.String()
}

func (__obf_262e7b6fc564b6bc *MapLiteral) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_262e7b6fc564b6bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_262e7b6fc564b6bc)
	for _, __obf_6b4b8e2c119a8325 := range __obf_262e7b6fc564b6bc.KeyValues {
		if __obf_f9df8023208e8f14 := __obf_6b4b8e2c119a8325.Key.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
		if __obf_f9df8023208e8f14 := __obf_6b4b8e2c119a8325.Value.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitMapLiteral(__obf_262e7b6fc564b6bc)
}

type QueryParam struct {
	LBracePos Pos
	RBracePos Pos
	Name      *Ident
	Type      ColumnType
}

func (__obf_d2b21b3f65eab8b8 *QueryParam) Start() Pos {
	return __obf_d2b21b3f65eab8b8.LBracePos
}

func (__obf_d2b21b3f65eab8b8 *QueryParam) End() Pos {
	return __obf_d2b21b3f65eab8b8.RBracePos
}

func (__obf_d2b21b3f65eab8b8 *QueryParam) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("{")
	__obf_81f411180e00afa5.WriteString(__obf_d2b21b3f65eab8b8.Name.String())
	__obf_81f411180e00afa5.WriteString(": ")
	__obf_81f411180e00afa5.WriteString(__obf_d2b21b3f65eab8b8.Type.String())
	__obf_81f411180e00afa5.WriteString("}")
	return __obf_81f411180e00afa5.String()
}

func (__obf_d2b21b3f65eab8b8 *QueryParam) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_d2b21b3f65eab8b8)
	defer __obf_df30fd40f64e3df6.Leave(__obf_d2b21b3f65eab8b8)
	if __obf_f9df8023208e8f14 := __obf_d2b21b3f65eab8b8.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_d2b21b3f65eab8b8.Type.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitQueryParam(__obf_d2b21b3f65eab8b8)
}

type ArrayParamList struct {
	LeftBracketPos  Pos
	RightBracketPos Pos
	Items           *ColumnExprList
}

func (__obf_573ad7930474241c *ArrayParamList) Start() Pos {
	return __obf_573ad7930474241c.LeftBracketPos
}

func (__obf_573ad7930474241c *ArrayParamList) End() Pos {
	return __obf_573ad7930474241c.RightBracketPos
}

func (__obf_573ad7930474241c *ArrayParamList) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("[")
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_573ad7930474241c.Items.Items {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
	}
	__obf_81f411180e00afa5.WriteString("]")
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *ArrayParamList) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Items.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitArrayParamList(__obf_573ad7930474241c)
}

type ObjectParams struct {
	Object Expr
	Params *ArrayParamList
}

func (__obf_c9a698edfa647e78 *ObjectParams) Start() Pos {
	return __obf_c9a698edfa647e78.Object.Start()
}

func (__obf_c9a698edfa647e78 *ObjectParams) End() Pos {
	return __obf_c9a698edfa647e78.Params.End()
}

func (__obf_c9a698edfa647e78 *ObjectParams) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Object.String())
	__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Params.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_c9a698edfa647e78 *ObjectParams) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Object.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Params.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitObjectParams(__obf_c9a698edfa647e78)
}

type FunctionExpr struct {
	Name   *Ident
	Params *ParamExprList
}

func (__obf_b3276d904e6fa4bf *FunctionExpr) Start() Pos {
	return __obf_b3276d904e6fa4bf.Name.__obf_90a4bf0f7d565865
}

func (__obf_b3276d904e6fa4bf *FunctionExpr) End() Pos {
	if __obf_b3276d904e6fa4bf.Params == nil {
		return __obf_b3276d904e6fa4bf.Name.End()
	}
	return __obf_b3276d904e6fa4bf.Params.RightParenPos
}

func (__obf_b3276d904e6fa4bf *FunctionExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Name.String())
	if __obf_b3276d904e6fa4bf.Params != nil {
		__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Params.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_b3276d904e6fa4bf *FunctionExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Params.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitFunctionExpr(__obf_b3276d904e6fa4bf)
}

type WindowFunctionExpr struct {
	Function *FunctionExpr
	OverPos  Pos
	OverExpr Expr
}

func (__obf_40eb153777c0d5d9 *WindowFunctionExpr) Start() Pos {
	return __obf_40eb153777c0d5d9.Function.Start()
}

func (__obf_40eb153777c0d5d9 *WindowFunctionExpr) End() Pos {
	return __obf_40eb153777c0d5d9.OverExpr.End()
}

func (__obf_40eb153777c0d5d9 *WindowFunctionExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.Function.String())
	__obf_81f411180e00afa5.WriteString(" OVER ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.OverExpr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WindowFunctionExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Function.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.OverExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitWindowFunctionExpr(__obf_40eb153777c0d5d9)
}

type TypedPlaceholder struct {
	LeftBracePos  Pos
	RightBracePos Pos
	Name          *Ident
	Type          ColumnType
}

func (__obf_53d0a43f0057ca12 *TypedPlaceholder) Start() Pos {
	return __obf_53d0a43f0057ca12.LeftBracePos
}

func (__obf_53d0a43f0057ca12 *TypedPlaceholder) End() Pos {
	return __obf_53d0a43f0057ca12.RightBracePos
}

func (__obf_53d0a43f0057ca12 *TypedPlaceholder) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("{")
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Name.String())
	__obf_81f411180e00afa5.WriteByte(':')
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Type.String())
	__obf_81f411180e00afa5.WriteString("}")
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TypedPlaceholder) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Type.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTypedPlaceholder(__obf_53d0a43f0057ca12)
}

type ColumnExpr struct {
	Expr  Expr
	Alias *Ident
}

func (__obf_aa8130793a1a40bc *ColumnExpr) Start() Pos {
	return __obf_aa8130793a1a40bc.Expr.Start()
}

func (__obf_aa8130793a1a40bc *ColumnExpr) End() Pos {
	if __obf_aa8130793a1a40bc.Alias != nil {
		return __obf_aa8130793a1a40bc.Alias.__obf_4806eb5085216a49
	}
	return __obf_aa8130793a1a40bc.Expr.End()
}

func (__obf_aa8130793a1a40bc *ColumnExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Expr.String())
	if __obf_aa8130793a1a40bc.Alias != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Alias.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ColumnExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.Alias != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Alias.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitColumnExpr(__obf_aa8130793a1a40bc)
}

type ColumnDef struct {
	NamePos   Pos
	ColumnEnd Pos
	Name      *NestedIdentifier
	Type      ColumnType
	NotNull   *NotNullLiteral

	DefaultExpr      Expr
	MaterializedExpr Expr
	AliasExpr        Expr

	Codec *CompressionCodec
	TTL   *TTLClause

	Comment          *StringLiteral
	CompressionCodec *Ident
	AutoIncrement    bool
	PrimaryKey       bool
	Unique           bool
	OnUpdate         *FunctionExpr
}

func (__obf_aa8130793a1a40bc *ColumnDef) GetName() string {
	if __obf_aa8130793a1a40bc.Name != nil && __obf_aa8130793a1a40bc.Name.Ident != nil {
		return __obf_aa8130793a1a40bc.Name.Ident.Name
	}
	return ""
}

func (__obf_aa8130793a1a40bc *ColumnDef) GetType() string {
	return __obf_aa8130793a1a40bc.Type.String()
}

func (__obf_aa8130793a1a40bc *ColumnDef) Nullable() bool {
	if __obf_aa8130793a1a40bc.NotNull != nil {
		return false
	}
	return true
}

func (__obf_aa8130793a1a40bc *ColumnDef) GetComment() string {
	if __obf_aa8130793a1a40bc.Comment != nil {
		return __obf_aa8130793a1a40bc.Comment.Literal
	}
	return ""
}

func (__obf_aa8130793a1a40bc *ColumnDef) Start() Pos {
	return __obf_aa8130793a1a40bc.Name.Start()
}

func (__obf_aa8130793a1a40bc *ColumnDef) End() Pos {
	return __obf_aa8130793a1a40bc.ColumnEnd
}

func (__obf_aa8130793a1a40bc *ColumnDef) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())
	if __obf_aa8130793a1a40bc.Type != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Type.String())
	}
	if __obf_aa8130793a1a40bc.PrimaryKey {
		__obf_81f411180e00afa5.WriteString(" PRIMARY KEY")
	}
	if __obf_aa8130793a1a40bc.AutoIncrement {
		__obf_81f411180e00afa5.WriteString(" AUTO_INCREMENT")
	}
	if __obf_aa8130793a1a40bc.OnUpdate != nil {
		__obf_81f411180e00afa5.WriteString(" ON UPDATE ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnUpdate.String())
	}
	if __obf_aa8130793a1a40bc.NotNull != nil {
		__obf_81f411180e00afa5.WriteString(" NOT NULL")
	}
	if __obf_aa8130793a1a40bc.DefaultExpr != nil {
		__obf_81f411180e00afa5.WriteString(" DEFAULT ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.DefaultExpr.String())
	}
	if __obf_aa8130793a1a40bc.MaterializedExpr != nil {
		__obf_81f411180e00afa5.WriteString(" MATERIALIZED ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.MaterializedExpr.String())
	}
	if __obf_aa8130793a1a40bc.AliasExpr != nil {
		__obf_81f411180e00afa5.WriteString(" ALIAS ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.AliasExpr.String())
	}
	if __obf_aa8130793a1a40bc.Codec != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Codec.String())
	}
	if __obf_aa8130793a1a40bc.TTL != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.TTL.String())
	}
	if __obf_aa8130793a1a40bc.Comment != nil {
		__obf_81f411180e00afa5.WriteString(" COMMENT ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Comment.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ColumnDef) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.Type != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Type.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.NotNull != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.NotNull.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}

	if __obf_aa8130793a1a40bc.DefaultExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.DefaultExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.MaterializedExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.MaterializedExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.AliasExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.AliasExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Codec != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Codec.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.TTL != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.TTL.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Comment != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Comment.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitColumnDef(__obf_aa8130793a1a40bc)
}

type ColumnType interface {
	Expr
	Type() string
}

type ScalarType struct {
	Name *Ident
}

func (__obf_0c5b8095bb1bcae5 *ScalarType) Start() Pos {
	return __obf_0c5b8095bb1bcae5.Name.__obf_90a4bf0f7d565865
}

func (__obf_0c5b8095bb1bcae5 *ScalarType) End() Pos {
	return __obf_0c5b8095bb1bcae5.Name.__obf_4806eb5085216a49
}

func (__obf_0c5b8095bb1bcae5 *ScalarType) String() string {
	return __obf_0c5b8095bb1bcae5.Name.String()
}

func (__obf_0c5b8095bb1bcae5 *ScalarType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitScalarType(__obf_0c5b8095bb1bcae5)
}

func (__obf_0c5b8095bb1bcae5 *ScalarType) Type() string {
	return __obf_0c5b8095bb1bcae5.Name.Name
}

type JSONPath struct {
	Idents []*Ident
}

func (__obf_43c5af23a40588a8 *JSONPath) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	for __obf_24e20f5c1f551690, __obf_db617a8291b612d1 := range __obf_43c5af23a40588a8.Idents {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(".")
		}
		__obf_81f411180e00afa5.WriteString(__obf_db617a8291b612d1.String())
	}
	return __obf_81f411180e00afa5.String()
}

type JSONOption struct {
	SkipPath        *JSONPath
	SkipRegex       *StringLiteral
	MaxDynamicPaths *NumberLiteral
	MaxDynamicTypes *NumberLiteral
}

func (__obf_43c5af23a40588a8 *JSONOption) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_43c5af23a40588a8.SkipPath != nil {
		__obf_81f411180e00afa5.WriteString("SKIP ")
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.SkipPath.String())
	}
	if __obf_43c5af23a40588a8.SkipRegex != nil {
		__obf_81f411180e00afa5.WriteString(" SKIP REGEXP ")
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.SkipRegex.String())
	}
	if __obf_43c5af23a40588a8.MaxDynamicPaths != nil {
		__obf_81f411180e00afa5.WriteString("max_dynamic_paths")
		__obf_81f411180e00afa5.WriteByte('=')
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.MaxDynamicPaths.String())
	}
	if __obf_43c5af23a40588a8.MaxDynamicTypes != nil {
		__obf_81f411180e00afa5.WriteString("max_dynamic_types")
		__obf_81f411180e00afa5.WriteByte('=')
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.MaxDynamicTypes.String())
	}
	return __obf_81f411180e00afa5.String()
}

type JSONOptions struct {
	LParen Pos
	RParen Pos
	Items  []*JSONOption
}

func (__obf_43c5af23a40588a8 *JSONOptions) Start() Pos {
	return __obf_43c5af23a40588a8.LParen
}

func (__obf_43c5af23a40588a8 *JSONOptions) End() Pos {
	return __obf_43c5af23a40588a8.RParen
}

func (__obf_43c5af23a40588a8 *JSONOptions) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_43c5af23a40588a8.Items {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

type JSONType struct {
	Name    *Ident
	Options *JSONOptions
}

func (__obf_43c5af23a40588a8 *JSONType) Start() Pos {
	return __obf_43c5af23a40588a8.Name.__obf_90a4bf0f7d565865
}

func (__obf_43c5af23a40588a8 *JSONType) End() Pos {
	if __obf_43c5af23a40588a8.Options != nil {
		return __obf_43c5af23a40588a8.Options.RParen
	}
	return __obf_43c5af23a40588a8.Name.__obf_4806eb5085216a49
}

func (__obf_43c5af23a40588a8 *JSONType) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.Name.String())
	if __obf_43c5af23a40588a8.Options != nil {
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.Options.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43c5af23a40588a8 *JSONType) Type() string {
	return __obf_43c5af23a40588a8.Name.Name
}

func (__obf_43c5af23a40588a8 *JSONType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43c5af23a40588a8)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43c5af23a40588a8)
	if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitJSONType(__obf_43c5af23a40588a8)
}

type PropertyType struct {
	Name *Ident
}

func (__obf_aa8130793a1a40bc *PropertyType) Start() Pos {
	return __obf_aa8130793a1a40bc.Name.__obf_90a4bf0f7d565865
}

func (__obf_aa8130793a1a40bc *PropertyType) End() Pos {
	return __obf_aa8130793a1a40bc.Name.__obf_4806eb5085216a49
}

func (__obf_aa8130793a1a40bc *PropertyType) String() string {
	return __obf_aa8130793a1a40bc.Name.String()
}

func (__obf_aa8130793a1a40bc *PropertyType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitPropertyType(__obf_aa8130793a1a40bc)
}

func (__obf_aa8130793a1a40bc *PropertyType) Type() string {
	return __obf_aa8130793a1a40bc.Name.Name
}

type TypeWithParams struct {
	LeftParenPos  Pos
	RightParenPos Pos
	Name          *Ident
	Params        []Literal
}

func (__obf_0c5b8095bb1bcae5 *TypeWithParams) Start() Pos {
	return __obf_0c5b8095bb1bcae5.Name.__obf_90a4bf0f7d565865
}

func (__obf_0c5b8095bb1bcae5 *TypeWithParams) End() Pos {
	return __obf_0c5b8095bb1bcae5.RightParenPos
}

func (__obf_0c5b8095bb1bcae5 *TypeWithParams) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Name.String())
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_e83989e56dfe4e56 := range __obf_0c5b8095bb1bcae5.Params {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_e83989e56dfe4e56.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *TypeWithParams) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for _, __obf_06e176fe747e32d2 := range __obf_0c5b8095bb1bcae5.Params {
		if __obf_f9df8023208e8f14 := __obf_06e176fe747e32d2.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTypeWithParams(__obf_0c5b8095bb1bcae5)
}

func (__obf_0c5b8095bb1bcae5 *TypeWithParams) Type() string {
	return __obf_0c5b8095bb1bcae5.Name.Name
}

type ComplexType struct {
	LeftParenPos  Pos
	RightParenPos Pos
	Name          *Ident
	Params        []ColumnType
}

func (__obf_aa8130793a1a40bc *ComplexType) Start() Pos {
	return __obf_aa8130793a1a40bc.Name.__obf_90a4bf0f7d565865
}

func (__obf_aa8130793a1a40bc *ComplexType) End() Pos {
	return __obf_aa8130793a1a40bc.RightParenPos
}

func (__obf_aa8130793a1a40bc *ComplexType) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_06e176fe747e32d2 := range __obf_aa8130793a1a40bc.Params {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_06e176fe747e32d2.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ComplexType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for _, __obf_06e176fe747e32d2 := range __obf_aa8130793a1a40bc.Params {
		if __obf_f9df8023208e8f14 := __obf_06e176fe747e32d2.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitComplexType(__obf_aa8130793a1a40bc)
}

func (__obf_aa8130793a1a40bc *ComplexType) Type() string {
	return __obf_aa8130793a1a40bc.Name.Name
}

type NestedType struct {
	LeftParenPos  Pos
	RightParenPos Pos
	Name          *Ident
	Columns       []Expr
}

func (__obf_ba4ac89e1e016a6c *NestedType) Start() Pos {
	return __obf_ba4ac89e1e016a6c.Name.__obf_90a4bf0f7d565865
}

func (__obf_ba4ac89e1e016a6c *NestedType) End() Pos {
	return __obf_ba4ac89e1e016a6c.RightParenPos
}

func (__obf_ba4ac89e1e016a6c *NestedType) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	// on the same level as the column type
	__obf_81f411180e00afa5.WriteString(__obf_ba4ac89e1e016a6c.Name.String())
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_45b9c150b55fd597 := range __obf_ba4ac89e1e016a6c.Columns {
		__obf_81f411180e00afa5.WriteString(__obf_45b9c150b55fd597.String())
		if __obf_24e20f5c1f551690 != len(__obf_ba4ac89e1e016a6c.Columns)-1 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
	}
	// right paren needs to be on the same level as the column
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_ba4ac89e1e016a6c *NestedType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for _, __obf_45b9c150b55fd597 := range __obf_ba4ac89e1e016a6c.Columns {
		if __obf_f9df8023208e8f14 := __obf_45b9c150b55fd597.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitNestedType(__obf_ba4ac89e1e016a6c)
}

func (__obf_ba4ac89e1e016a6c *NestedType) Type() string {
	return __obf_ba4ac89e1e016a6c.Name.Name
}

type CompressionCodec struct {
	CodecPos      Pos
	RightParenPos Pos
	Type          *Ident
	TypeLevel     *NumberLiteral
	Name          *Ident
	Level         *NumberLiteral // compression level
}

func (__obf_aa8130793a1a40bc *CompressionCodec) Start() Pos {
	return __obf_aa8130793a1a40bc.CodecPos
}

func (__obf_aa8130793a1a40bc *CompressionCodec) End() Pos {
	return __obf_aa8130793a1a40bc.RightParenPos
}

func (__obf_aa8130793a1a40bc *CompressionCodec) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CODEC(")
	if __obf_aa8130793a1a40bc.Type != nil {
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Type.String())
		if __obf_aa8130793a1a40bc.TypeLevel != nil {
			__obf_81f411180e00afa5.WriteByte('(')
			__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.TypeLevel.String())
			__obf_81f411180e00afa5.WriteByte(')')
		}
		__obf_81f411180e00afa5.WriteByte(',')
		__obf_81f411180e00afa5.WriteByte(' ')
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())
	if __obf_aa8130793a1a40bc.Level != nil {
		__obf_81f411180e00afa5.WriteByte('(')
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Level.String())
		__obf_81f411180e00afa5.WriteByte(')')
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CompressionCodec) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Type.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.TypeLevel != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.TypeLevel.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.Level != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Level.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCompressionCodec(__obf_aa8130793a1a40bc)
}

type Literal interface {
	Expr
}

type NumberLiteral struct {
	NumPos  Pos
	NumEnd  Pos
	Literal string
	Base    int
}

func (__obf_ba4ac89e1e016a6c *NumberLiteral) Start() Pos {
	return __obf_ba4ac89e1e016a6c.NumPos
}

func (__obf_ba4ac89e1e016a6c *NumberLiteral) End() Pos {
	return __obf_ba4ac89e1e016a6c.NumEnd
}

func (__obf_ba4ac89e1e016a6c *NumberLiteral) String() string {
	return __obf_ba4ac89e1e016a6c.Literal
}

func (__obf_ba4ac89e1e016a6c *NumberLiteral) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	return __obf_df30fd40f64e3df6.VisitNumberLiteral(__obf_ba4ac89e1e016a6c)
}

type StringLiteral struct {
	LiteralPos Pos
	LiteralEnd Pos
	Literal    string
}

func (__obf_0c5b8095bb1bcae5 *StringLiteral) Start() Pos {
	return __obf_0c5b8095bb1bcae5.LiteralPos
}

func (__obf_0c5b8095bb1bcae5 *StringLiteral) End() Pos {
	return __obf_0c5b8095bb1bcae5.LiteralEnd
}

func (__obf_0c5b8095bb1bcae5 *StringLiteral) String() string {
	return "'" + __obf_0c5b8095bb1bcae5.Literal + "'"
}

func (__obf_0c5b8095bb1bcae5 *StringLiteral) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	return __obf_df30fd40f64e3df6.VisitStringLiteral(__obf_0c5b8095bb1bcae5)
}

type PlaceHolder struct {
	PlaceholderPos Pos
	PlaceHolderEnd Pos
	Type           string
}

func (__obf_6c08726dd835665f *PlaceHolder) Start() Pos {
	return __obf_6c08726dd835665f.PlaceholderPos
}

func (__obf_6c08726dd835665f *PlaceHolder) End() Pos {
	return __obf_6c08726dd835665f.PlaceHolderEnd
}

func (__obf_6c08726dd835665f *PlaceHolder) String() string {
	return __obf_6c08726dd835665f.Type
}

func (__obf_6c08726dd835665f *PlaceHolder) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	return __obf_df30fd40f64e3df6.VisitPlaceHolderExpr(__obf_6c08726dd835665f)
}

type RatioExpr struct {
	Numerator *NumberLiteral
	// numberLiteral (SLASH numberLiteral)?
	Denominator *NumberLiteral
}

func (__obf_43388c257a6fdab3 *RatioExpr) Start() Pos {
	return __obf_43388c257a6fdab3.Numerator.NumPos
}

func (__obf_43388c257a6fdab3 *RatioExpr) End() Pos {
	if __obf_43388c257a6fdab3.Denominator != nil {
		return __obf_43388c257a6fdab3.Denominator.NumEnd
	}
	return __obf_43388c257a6fdab3.Numerator.NumEnd
}

func (__obf_43388c257a6fdab3 *RatioExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Numerator.String())
	if __obf_43388c257a6fdab3.Denominator != nil {
		__obf_81f411180e00afa5.WriteString("/")
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.Denominator.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43388c257a6fdab3 *RatioExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43388c257a6fdab3)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43388c257a6fdab3)
	if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Numerator.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_43388c257a6fdab3.Denominator != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.Denominator.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitRatioExpr(__obf_43388c257a6fdab3)
}

type EnumValue struct {
	Name  *StringLiteral
	Value *NumberLiteral
}

func (__obf_76a7b9ee242f4947 *EnumValue) Start() Pos {
	return __obf_76a7b9ee242f4947.Name.Start()
}

func (__obf_76a7b9ee242f4947 *EnumValue) End() Pos {
	return __obf_76a7b9ee242f4947.Value.End()
}

func (__obf_76a7b9ee242f4947 *EnumValue) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Name.String())
	__obf_81f411180e00afa5.WriteByte('=')
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Value.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_76a7b9ee242f4947 *EnumValue) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_76a7b9ee242f4947)
	defer __obf_df30fd40f64e3df6.Leave(__obf_76a7b9ee242f4947)
	if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Value.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitEnumValue(__obf_76a7b9ee242f4947)
}

type EnumType struct {
	Name    *Ident
	ListPos Pos
	ListEnd Pos
	Values  []EnumValue
}

func (__obf_76a7b9ee242f4947 *EnumType) Start() Pos {
	return __obf_76a7b9ee242f4947.ListPos
}

func (__obf_76a7b9ee242f4947 *EnumType) End() Pos {
	return __obf_76a7b9ee242f4947.ListEnd
}

func (__obf_76a7b9ee242f4947 *EnumType) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Name.String())
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_0411db7f08d29a6d := range __obf_76a7b9ee242f4947.Values {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_0411db7f08d29a6d.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_76a7b9ee242f4947 *EnumType) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_76a7b9ee242f4947)
	defer __obf_df30fd40f64e3df6.Leave(__obf_76a7b9ee242f4947)
	if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for __obf_24e20f5c1f551690 := range __obf_76a7b9ee242f4947.Values {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Values[__obf_24e20f5c1f551690].Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitEnumType(__obf_76a7b9ee242f4947)
}

func (__obf_76a7b9ee242f4947 *EnumType) Type() string {
	return __obf_76a7b9ee242f4947.Name.Name
}

type IntervalExpr struct {
	// INTERVAL keyword position which might be omitted(IntervalPos = 0)
	IntervalPos Pos

	Expr Expr
	Unit *Ident
}

func (__obf_24e20f5c1f551690 *IntervalExpr) Start() Pos {
	if __obf_24e20f5c1f551690.IntervalPos != 0 {
		return __obf_24e20f5c1f551690.IntervalPos
	}
	return __obf_24e20f5c1f551690.Expr.Start()
}

func (__obf_24e20f5c1f551690 *IntervalExpr) End() Pos {
	return __obf_24e20f5c1f551690.Unit.End()
}

func (__obf_24e20f5c1f551690 *IntervalExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_24e20f5c1f551690.IntervalPos != 0 {
		__obf_81f411180e00afa5.WriteString("INTERVAL ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.Expr.String())
	__obf_81f411180e00afa5.WriteByte(' ')
	__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.Unit.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_24e20f5c1f551690 *IntervalExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_24e20f5c1f551690)
	defer __obf_df30fd40f64e3df6.Leave(__obf_24e20f5c1f551690)
	if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.Unit.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitIntervalExpr(__obf_24e20f5c1f551690)
}

// TODO(@git-hulk): split into EngineClause and EngineExpr
type EngineExpr struct {
	EnginePos   Pos
	EngineEnd   Pos
	Name        string
	Params      *ParamExprList
	PrimaryKey  *PrimaryKeyClause
	PartitionBy *PartitionByClause
	SampleBy    *SampleByClause
	TTL         *TTLClause
	Settings    *SettingsClause
	OrderBy     *OrderByClause
}

func (__obf_76a7b9ee242f4947 *EngineExpr) Start() Pos {
	return __obf_76a7b9ee242f4947.EnginePos
}

func (__obf_76a7b9ee242f4947 *EngineExpr) End() Pos {
	return __obf_76a7b9ee242f4947.EngineEnd
}

func (__obf_76a7b9ee242f4947 *EngineExpr) String() string {
	// align with the engine level
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(" ENGINE = ")
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Name)
	if __obf_76a7b9ee242f4947.Params != nil {
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Params.String())
	}
	if __obf_76a7b9ee242f4947.PrimaryKey != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.PrimaryKey.String())
	}
	if __obf_76a7b9ee242f4947.PartitionBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.PartitionBy.String())
	}
	if __obf_76a7b9ee242f4947.SampleBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.SampleBy.String())
	}
	if __obf_76a7b9ee242f4947.TTL != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.TTL.String())
	}
	if __obf_76a7b9ee242f4947.Settings != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Settings.String())
	}
	if __obf_76a7b9ee242f4947.OrderBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.OrderBy.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_76a7b9ee242f4947 *EngineExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_76a7b9ee242f4947)
	defer __obf_df30fd40f64e3df6.Leave(__obf_76a7b9ee242f4947)
	if __obf_76a7b9ee242f4947.Params != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Params.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_76a7b9ee242f4947.PrimaryKey != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.PrimaryKey.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_76a7b9ee242f4947.PartitionBy != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.PartitionBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_76a7b9ee242f4947.SampleBy != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.SampleBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_76a7b9ee242f4947.TTL != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.TTL.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_76a7b9ee242f4947.Settings != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Settings.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_76a7b9ee242f4947.OrderBy != nil {
		if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.OrderBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitEngineExpr(__obf_76a7b9ee242f4947)
}

type ColumnTypeExpr struct {
	Name *Ident
}

func (__obf_aa8130793a1a40bc *ColumnTypeExpr) Start() Pos {
	return __obf_aa8130793a1a40bc.Name.__obf_90a4bf0f7d565865
}

func (__obf_aa8130793a1a40bc *ColumnTypeExpr) End() Pos {
	return __obf_aa8130793a1a40bc.Name.__obf_4806eb5085216a49
}

func (__obf_aa8130793a1a40bc *ColumnTypeExpr) String() string {
	return __obf_aa8130793a1a40bc.Name.String()
}

func (__obf_aa8130793a1a40bc *ColumnTypeExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitColumnTypeExpr(__obf_aa8130793a1a40bc)
}

type ColumnArgList struct {
	Distinct      bool
	LeftParenPos  Pos
	RightParenPos Pos
	Items         []Expr
}

func (__obf_aa8130793a1a40bc *ColumnArgList) Start() Pos {
	return __obf_aa8130793a1a40bc.LeftParenPos
}

func (__obf_aa8130793a1a40bc *ColumnArgList) End() Pos {
	return __obf_aa8130793a1a40bc.RightParenPos
}

func (__obf_aa8130793a1a40bc *ColumnArgList) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_aa8130793a1a40bc.Items {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ColumnArgList) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	for _, __obf_38c6c44eb0a21d0d := range __obf_aa8130793a1a40bc.Items {
		if __obf_f9df8023208e8f14 := __obf_38c6c44eb0a21d0d.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitColumnArgList(__obf_aa8130793a1a40bc)
}

type ColumnExprList struct {
	ListPos     Pos
	ListEnd     Pos
	HasDistinct bool
	Items       []Expr
}

func (__obf_aa8130793a1a40bc *ColumnExprList) Start() Pos {
	return __obf_aa8130793a1a40bc.ListPos
}

func (__obf_aa8130793a1a40bc *ColumnExprList) End() Pos {
	return __obf_aa8130793a1a40bc.ListEnd
}

func (__obf_aa8130793a1a40bc *ColumnExprList) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_aa8130793a1a40bc.HasDistinct {
		__obf_81f411180e00afa5.WriteString("DISTINCT ")
	}
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_aa8130793a1a40bc.Items {
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
		if __obf_24e20f5c1f551690 != len(__obf_aa8130793a1a40bc.Items)-1 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ColumnExprList) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	for _, __obf_38c6c44eb0a21d0d := range __obf_aa8130793a1a40bc.Items {
		if __obf_f9df8023208e8f14 := __obf_38c6c44eb0a21d0d.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitColumnExprList(__obf_aa8130793a1a40bc)
}

type WhenClause struct {
	WhenPos Pos
	ThenPos Pos
	When    Expr
	Then    Expr
	ElsePos Pos
	Else    Expr
}

func (__obf_40eb153777c0d5d9 *WhenClause) Start() Pos {
	return __obf_40eb153777c0d5d9.WhenPos
}

func (__obf_40eb153777c0d5d9 *WhenClause) End() Pos {
	if __obf_40eb153777c0d5d9.Else != nil {
		return __obf_40eb153777c0d5d9.Else.End()
	}
	return __obf_40eb153777c0d5d9.Then.End()
}

func (__obf_40eb153777c0d5d9 *WhenClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("WHEN ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.When.String())
	__obf_81f411180e00afa5.WriteString(" THEN ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.Then.String())
	if __obf_40eb153777c0d5d9.Else != nil {
		__obf_81f411180e00afa5.WriteString(" ELSE ")
		__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.Else.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WhenClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.When.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Then.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_40eb153777c0d5d9.Else != nil {
		if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Else.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitWhenExpr(__obf_40eb153777c0d5d9)
}

type CaseExpr struct {
	CasePos Pos
	EndPos  Pos
	Expr    Expr // optional
	Whens   []*WhenClause
	ElsePos Pos
	Else    Expr
}

func (__obf_aa8130793a1a40bc *CaseExpr) Start() Pos {
	return __obf_aa8130793a1a40bc.CasePos
}

func (__obf_aa8130793a1a40bc *CaseExpr) End() Pos {
	return __obf_aa8130793a1a40bc.EndPos
}

func (__obf_aa8130793a1a40bc *CaseExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CASE ")
	if __obf_aa8130793a1a40bc.Expr != nil {
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Expr.String())
	}
	for _, __obf_cc7ccb3792419f25 := range __obf_aa8130793a1a40bc.Whens {
		__obf_81f411180e00afa5.WriteString(__obf_cc7ccb3792419f25.String())
	}
	if __obf_aa8130793a1a40bc.Else != nil {
		__obf_81f411180e00afa5.WriteString(" ELSE ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Else.String())
	}
	__obf_81f411180e00afa5.WriteString(" END")
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CaseExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_aa8130793a1a40bc.Expr != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_cc7ccb3792419f25 := range __obf_aa8130793a1a40bc.Whens {
		if __obf_f9df8023208e8f14 := __obf_cc7ccb3792419f25.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Else != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Else.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCaseExpr(__obf_aa8130793a1a40bc)
}

type CastExpr struct {
	CastPos   Pos
	Expr      Expr
	Separator string
	AsPos     Pos
	AsType    Expr
}

func (__obf_aa8130793a1a40bc *CastExpr) Start() Pos {
	return __obf_aa8130793a1a40bc.CastPos
}

func (__obf_aa8130793a1a40bc *CastExpr) End() Pos {
	return __obf_aa8130793a1a40bc.AsType.End()
}

func (__obf_aa8130793a1a40bc *CastExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CAST(")
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Expr.String())
	if __obf_aa8130793a1a40bc.Separator == "," {
		__obf_81f411180e00afa5.WriteString(", ")
	} else {
		__obf_81f411180e00afa5.WriteString(" AS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.AsType.String())
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CastExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.AsType.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitCastExpr(__obf_aa8130793a1a40bc)
}

type WithClause struct {
	WithPos Pos
	EndPos  Pos
	CTEs    []*CTEStmt
}

func (__obf_40eb153777c0d5d9 *WithClause) Start() Pos {
	return __obf_40eb153777c0d5d9.WithPos
}

func (__obf_40eb153777c0d5d9 *WithClause) End() Pos {
	return __obf_40eb153777c0d5d9.EndPos
}

func (__obf_40eb153777c0d5d9 *WithClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("WITH ")
	for __obf_24e20f5c1f551690, __obf_38af2c8d9b04546c := range __obf_40eb153777c0d5d9.CTEs {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38af2c8d9b04546c.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WithClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	for _, __obf_38af2c8d9b04546c := range __obf_40eb153777c0d5d9.CTEs {
		if __obf_f9df8023208e8f14 := __obf_38af2c8d9b04546c.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitWithExpr(__obf_40eb153777c0d5d9)
}

type TopClause struct {
	TopPos   Pos
	TopEnd   Pos
	Number   *NumberLiteral
	WithTies bool
}

func (__obf_53d0a43f0057ca12 *TopClause) Start() Pos {
	return __obf_53d0a43f0057ca12.TopPos
}

func (__obf_53d0a43f0057ca12 *TopClause) End() Pos {
	return __obf_53d0a43f0057ca12.TopEnd
}

func (__obf_53d0a43f0057ca12 *TopClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("TOP ")
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Number.Literal)
	if __obf_53d0a43f0057ca12.WithTies {
		return "WITH TIES"
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TopClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Number.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitTopExpr(__obf_53d0a43f0057ca12)
}

type CreateLiveView struct {
	CreatePos    Pos
	StatementEnd Pos
	Name         *TableIdentifier
	IfNotExists  bool
	UUID         *UUID
	OnCluster    *ClusterClause
	Destination  *DestinationClause
	TableSchema  *SchemaClause
	WithTimeout  *WithTimeoutClause
	SubQuery     *SubQuery
}

func (__obf_aa8130793a1a40bc *CreateLiveView) Type() string {
	return "LIVE_VIEW"
}

func (__obf_aa8130793a1a40bc *CreateLiveView) Start() Pos {
	return __obf_aa8130793a1a40bc.CreatePos
}

func (__obf_aa8130793a1a40bc *CreateLiveView) End() Pos {
	return __obf_aa8130793a1a40bc.StatementEnd
}

func (__obf_aa8130793a1a40bc *CreateLiveView) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CREATE LIVE VIEW ")
	if __obf_aa8130793a1a40bc.IfNotExists {
		__obf_81f411180e00afa5.WriteString("IF NOT EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Name.String())

	if __obf_aa8130793a1a40bc.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.OnCluster.String())
	}

	if __obf_aa8130793a1a40bc.WithTimeout != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.WithTimeout.String())
	}

	if __obf_aa8130793a1a40bc.Destination != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Destination.String())
	}

	if __obf_aa8130793a1a40bc.TableSchema != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.TableSchema.String())
	}

	if __obf_aa8130793a1a40bc.SubQuery != nil {
		__obf_81f411180e00afa5.WriteString(" AS ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.SubQuery.String())
	}

	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CreateLiveView) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.UUID != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.UUID.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.Destination != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Destination.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.TableSchema != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.TableSchema.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.WithTimeout != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.WithTimeout.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_aa8130793a1a40bc.SubQuery != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.SubQuery.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCreateLiveView(__obf_aa8130793a1a40bc)
}

type WithTimeoutClause struct {
	WithTimeoutPos Pos
	Expr           Expr
	Number         *NumberLiteral
}

func (__obf_40eb153777c0d5d9 *WithTimeoutClause) Start() Pos {
	return __obf_40eb153777c0d5d9.WithTimeoutPos
}

func (__obf_40eb153777c0d5d9 *WithTimeoutClause) End() Pos {
	return __obf_40eb153777c0d5d9.Number.End()
}

func (__obf_40eb153777c0d5d9 *WithTimeoutClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("WITH TIMEOUT ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.Number.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WithTimeoutClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Number.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitWithTimeoutExpr(__obf_40eb153777c0d5d9)
}

type TableExpr struct {
	TablePos Pos
	TableEnd Pos
	Alias    *AliasExpr
	Expr     Expr
	HasFinal bool
}

func (__obf_53d0a43f0057ca12 *TableExpr) Start() Pos {
	return __obf_53d0a43f0057ca12.TablePos
}

func (__obf_53d0a43f0057ca12 *TableExpr) End() Pos {
	return __obf_53d0a43f0057ca12.TableEnd
}

func (__obf_53d0a43f0057ca12 *TableExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Expr.String())
	if __obf_53d0a43f0057ca12.Alias != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Alias.String())
	}
	if __obf_53d0a43f0057ca12.HasFinal {
		__obf_81f411180e00afa5.WriteString(" FINAL")
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TableExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_53d0a43f0057ca12.Alias != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Alias.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTableExpr(__obf_53d0a43f0057ca12)
}

type OnClause struct {
	OnPos Pos
	On    *ColumnExprList
}

func (__obf_c9a698edfa647e78 *OnClause) Start() Pos {
	return __obf_c9a698edfa647e78.OnPos
}

func (__obf_c9a698edfa647e78 *OnClause) End() Pos {
	return __obf_c9a698edfa647e78.On.End()
}

func (__obf_c9a698edfa647e78 *OnClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("ON ")
	__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.On.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_c9a698edfa647e78 *OnClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.On.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitOnExpr(__obf_c9a698edfa647e78)
}

type UsingClause struct {
	UsingPos Pos
	Using    *ColumnExprList
}

func (__obf_7b2e15a5ad03d9bd *UsingClause) Start() Pos {
	return __obf_7b2e15a5ad03d9bd.UsingPos
}

func (__obf_7b2e15a5ad03d9bd *UsingClause) End() Pos {
	return __obf_7b2e15a5ad03d9bd.Using.End()
}

func (__obf_7b2e15a5ad03d9bd *UsingClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("USING ")
	__obf_81f411180e00afa5.WriteString(__obf_7b2e15a5ad03d9bd.Using.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_7b2e15a5ad03d9bd *UsingClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_7b2e15a5ad03d9bd)
	defer __obf_df30fd40f64e3df6.Leave(__obf_7b2e15a5ad03d9bd)
	if __obf_f9df8023208e8f14 := __obf_7b2e15a5ad03d9bd.Using.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitUsingExpr(__obf_7b2e15a5ad03d9bd)
}

type JoinExpr struct {
	JoinPos     Pos
	Left        Expr
	Right       Expr
	Modifiers   []string
	Constraints Expr
}

func (__obf_43c5af23a40588a8 *JoinExpr) Start() Pos {
	return __obf_43c5af23a40588a8.JoinPos
}

func (__obf_43c5af23a40588a8 *JoinExpr) End() Pos {
	return __obf_43c5af23a40588a8.Left.End()
}

func __obf_dd792185b249d584(__obf_81f411180e00afa5 *strings.Builder, __obf_59d5298954456b06 Expr) {
	__obf_fb4add2b079e33e7, __obf_67c6590942e60f75 := __obf_59d5298954456b06.(*JoinExpr)
	if !__obf_67c6590942e60f75 {
		__obf_81f411180e00afa5.WriteString(",")
		__obf_81f411180e00afa5.WriteString(__obf_59d5298954456b06.String())
		return
	}

	if len(__obf_fb4add2b079e33e7.Modifiers) == 0 {
		__obf_81f411180e00afa5.WriteString(",")
	} else {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(strings.Join(__obf_fb4add2b079e33e7.Modifiers, " "))
		__obf_81f411180e00afa5.WriteByte(' ')
	}
	__obf_81f411180e00afa5.WriteString(__obf_fb4add2b079e33e7.Left.String())
	if __obf_fb4add2b079e33e7.Constraints != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_fb4add2b079e33e7.Constraints.String())
	}
	if __obf_fb4add2b079e33e7.Right != nil {
		__obf_dd792185b249d584(__obf_81f411180e00afa5, __obf_fb4add2b079e33e7.Right)
	}
}

func (__obf_43c5af23a40588a8 *JoinExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.Left.String())
	if __obf_43c5af23a40588a8.Right != nil {
		__obf_dd792185b249d584(&__obf_81f411180e00afa5, __obf_43c5af23a40588a8.Right)
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43c5af23a40588a8 *JoinExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43c5af23a40588a8)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43c5af23a40588a8)
	if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.Left.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_43c5af23a40588a8.Right != nil {
		if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.Right.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_43c5af23a40588a8.Constraints != nil {
		if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.Constraints.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitJoinExpr(__obf_43c5af23a40588a8)
}

type JoinConstraintClause struct {
	ConstraintPos Pos
	On            *ColumnExprList
	Using         *ColumnExprList
}

func (__obf_43c5af23a40588a8 *JoinConstraintClause) Start() Pos {
	return __obf_43c5af23a40588a8.ConstraintPos
}

func (__obf_43c5af23a40588a8 *JoinConstraintClause) End() Pos {
	if __obf_43c5af23a40588a8.On != nil {
		return __obf_43c5af23a40588a8.On.End()
	}
	return __obf_43c5af23a40588a8.Using.End()
}

func (__obf_43c5af23a40588a8 *JoinConstraintClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_43c5af23a40588a8.On != nil {
		__obf_81f411180e00afa5.WriteString("ON ")
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.On.String())
	} else {
		__obf_81f411180e00afa5.WriteString("USING ")
		__obf_81f411180e00afa5.WriteString(__obf_43c5af23a40588a8.Using.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43c5af23a40588a8 *JoinConstraintClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43c5af23a40588a8)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43c5af23a40588a8)
	if __obf_43c5af23a40588a8.On != nil {
		if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.On.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_43c5af23a40588a8.Using != nil {
		if __obf_f9df8023208e8f14 := __obf_43c5af23a40588a8.Using.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitJoinConstraintExpr(__obf_43c5af23a40588a8)
}

type FromClause struct {
	FromPos Pos
	Expr    Expr
}

func (__obf_b3276d904e6fa4bf *FromClause) Start() Pos {
	return __obf_b3276d904e6fa4bf.FromPos
}

func (__obf_b3276d904e6fa4bf *FromClause) End() Pos {
	return __obf_b3276d904e6fa4bf.Expr.End()
}

func (__obf_b3276d904e6fa4bf *FromClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("FROM ")
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_b3276d904e6fa4bf *FromClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitFromExpr(__obf_b3276d904e6fa4bf)
}

type IsNullExpr struct {
	IsPos Pos
	Expr  Expr
}

func (__obf_ba4ac89e1e016a6c *IsNullExpr) Start() Pos {
	return __obf_ba4ac89e1e016a6c.IsPos
}

func (__obf_ba4ac89e1e016a6c *IsNullExpr) End() Pos {
	return __obf_ba4ac89e1e016a6c.Expr.End()
}

func (__obf_ba4ac89e1e016a6c *IsNullExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_ba4ac89e1e016a6c.Expr.String())
	__obf_81f411180e00afa5.WriteString(" IS NULL")
	return __obf_81f411180e00afa5.String()
}

func (__obf_ba4ac89e1e016a6c *IsNullExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitIsNullExpr(__obf_ba4ac89e1e016a6c)
}

type IsNotNullExpr struct {
	IsPos Pos
	Expr  Expr
}

func (__obf_ba4ac89e1e016a6c *IsNotNullExpr) Start() Pos {
	return __obf_ba4ac89e1e016a6c.Expr.Start()
}

func (__obf_ba4ac89e1e016a6c *IsNotNullExpr) End() Pos {
	return __obf_ba4ac89e1e016a6c.Expr.End()
}

func (__obf_ba4ac89e1e016a6c *IsNotNullExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_ba4ac89e1e016a6c.Expr.String())
	__obf_81f411180e00afa5.WriteString(" IS NOT NULL")
	return __obf_81f411180e00afa5.String()
}

func (__obf_ba4ac89e1e016a6c *IsNotNullExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitIsNotNullExpr(__obf_ba4ac89e1e016a6c)
}

type AliasExpr struct {
	Expr     Expr
	AliasPos Pos
	Alias    Expr
}

func (__obf_573ad7930474241c *AliasExpr) Start() Pos {
	return __obf_573ad7930474241c.AliasPos
}

func (__obf_573ad7930474241c *AliasExpr) End() Pos {
	return __obf_573ad7930474241c.Alias.End()
}

func (__obf_573ad7930474241c *AliasExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if _, __obf_3df37c9df4b29747 := __obf_573ad7930474241c.Expr.(*SelectQuery); __obf_3df37c9df4b29747 {
		__obf_81f411180e00afa5.WriteByte('(')
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Expr.String())
		__obf_81f411180e00afa5.WriteByte(')')
	} else {
		__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Expr.String())
	}
	__obf_81f411180e00afa5.WriteString(" AS ")
	__obf_81f411180e00afa5.WriteString(__obf_573ad7930474241c.Alias.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_573ad7930474241c *AliasExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Alias.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitAliasExpr(__obf_573ad7930474241c)
}

type WhereClause struct {
	WherePos Pos
	Expr     Expr
}

func (__obf_40eb153777c0d5d9 *WhereClause) Start() Pos {
	return __obf_40eb153777c0d5d9.WherePos
}

func (__obf_40eb153777c0d5d9 *WhereClause) End() Pos {
	return __obf_40eb153777c0d5d9.Expr.End()
}

func (__obf_40eb153777c0d5d9 *WhereClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("WHERE ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.Expr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WhereClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitWhereExpr(__obf_40eb153777c0d5d9)
}

type PrewhereClause struct {
	PrewherePos Pos
	Expr        Expr
}

func (__obf_40eb153777c0d5d9 *PrewhereClause) Start() Pos {
	return __obf_40eb153777c0d5d9.PrewherePos
}

func (__obf_40eb153777c0d5d9 *PrewhereClause) End() Pos {
	return __obf_40eb153777c0d5d9.Expr.End()
}

func (__obf_40eb153777c0d5d9 *PrewhereClause) String() string {
	return "PREWHERE " + __obf_40eb153777c0d5d9.Expr.String()
}

func (__obf_40eb153777c0d5d9 *PrewhereClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitPrewhereExpr(__obf_40eb153777c0d5d9)
}

type GroupByClause struct {
	GroupByPos    Pos
	GroupByEnd    Pos
	AggregateType string
	Expr          Expr
	WithCube      bool
	WithRollup    bool
	WithTotals    bool
}

func (__obf_cb1f4bf8e9af4594 *GroupByClause) Start() Pos {
	return __obf_cb1f4bf8e9af4594.GroupByPos
}

func (__obf_cb1f4bf8e9af4594 *GroupByClause) End() Pos {
	return __obf_cb1f4bf8e9af4594.GroupByEnd
}

func (__obf_cb1f4bf8e9af4594 *GroupByClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("GROUP BY ")
	if __obf_cb1f4bf8e9af4594.AggregateType != "" {
		__obf_81f411180e00afa5.WriteString(__obf_cb1f4bf8e9af4594.AggregateType)
	}
	if __obf_cb1f4bf8e9af4594.Expr != nil {
		__obf_81f411180e00afa5.WriteString(__obf_cb1f4bf8e9af4594.Expr.String())
	}
	if __obf_cb1f4bf8e9af4594.WithCube {
		__obf_81f411180e00afa5.WriteString(" WITH CUBE")
	}
	if __obf_cb1f4bf8e9af4594.WithRollup {
		__obf_81f411180e00afa5.WriteString(" WITH ROLLUP")
	}
	if __obf_cb1f4bf8e9af4594.WithTotals {
		__obf_81f411180e00afa5.WriteString(" WITH TOTALS")
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_cb1f4bf8e9af4594 *GroupByClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_cb1f4bf8e9af4594)
	defer __obf_df30fd40f64e3df6.Leave(__obf_cb1f4bf8e9af4594)
	if __obf_cb1f4bf8e9af4594.Expr != nil {
		if __obf_f9df8023208e8f14 := __obf_cb1f4bf8e9af4594.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitGroupByExpr(__obf_cb1f4bf8e9af4594)
}

type HavingClause struct {
	HavingPos Pos
	Expr      Expr
}

func (__obf_3930747b6a397bfb *HavingClause) Start() Pos {
	return __obf_3930747b6a397bfb.HavingPos
}

func (__obf_3930747b6a397bfb *HavingClause) End() Pos {
	return __obf_3930747b6a397bfb.Expr.End()
}

func (__obf_3930747b6a397bfb *HavingClause) String() string {
	return "HAVING " + __obf_3930747b6a397bfb.Expr.String()
}

func (__obf_3930747b6a397bfb *HavingClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_3930747b6a397bfb)
	defer __obf_df30fd40f64e3df6.Leave(__obf_3930747b6a397bfb)
	if __obf_f9df8023208e8f14 := __obf_3930747b6a397bfb.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitHavingExpr(__obf_3930747b6a397bfb)
}

type LimitClause struct {
	LimitPos Pos
	Limit    Expr
	Offset   Expr
}

func (__obf_1d199ad45daf2826 *LimitClause) Start() Pos {
	return __obf_1d199ad45daf2826.LimitPos
}

func (__obf_1d199ad45daf2826 *LimitClause) End() Pos {
	if __obf_1d199ad45daf2826.Offset != nil {
		return __obf_1d199ad45daf2826.Offset.End()
	}
	return __obf_1d199ad45daf2826.Limit.End()
}

func (__obf_1d199ad45daf2826 *LimitClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("LIMIT ")
	__obf_81f411180e00afa5.WriteString(__obf_1d199ad45daf2826.Limit.String())
	if __obf_1d199ad45daf2826.Offset != nil {
		__obf_81f411180e00afa5.WriteString(" OFFSET ")
		__obf_81f411180e00afa5.WriteString(__obf_1d199ad45daf2826.Offset.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_1d199ad45daf2826 *LimitClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_1d199ad45daf2826)
	defer __obf_df30fd40f64e3df6.Leave(__obf_1d199ad45daf2826)
	if __obf_f9df8023208e8f14 := __obf_1d199ad45daf2826.Limit.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_1d199ad45daf2826.Offset != nil {
		if __obf_f9df8023208e8f14 := __obf_1d199ad45daf2826.Offset.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitLimitExpr(__obf_1d199ad45daf2826)
}

type LimitByClause struct {
	Limit  *LimitClause
	ByExpr *ColumnExprList
}

func (__obf_1d199ad45daf2826 *LimitByClause) Start() Pos {
	return __obf_1d199ad45daf2826.Limit.Start()
}

func (__obf_1d199ad45daf2826 *LimitByClause) End() Pos {
	if __obf_1d199ad45daf2826.ByExpr != nil {
		return __obf_1d199ad45daf2826.ByExpr.End()
	}
	if __obf_1d199ad45daf2826.Limit != nil {
		return __obf_1d199ad45daf2826.Limit.End()
	}
	return __obf_1d199ad45daf2826.Limit.End()
}

func (__obf_1d199ad45daf2826 *LimitByClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_1d199ad45daf2826.Limit != nil {
		__obf_81f411180e00afa5.WriteString(__obf_1d199ad45daf2826.Limit.String())
	}
	if __obf_1d199ad45daf2826.ByExpr != nil {
		__obf_81f411180e00afa5.WriteString(" BY ")
		__obf_81f411180e00afa5.WriteString(__obf_1d199ad45daf2826.ByExpr.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_1d199ad45daf2826 *LimitByClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_1d199ad45daf2826)
	defer __obf_df30fd40f64e3df6.Leave(__obf_1d199ad45daf2826)
	if __obf_1d199ad45daf2826.Limit != nil {
		if __obf_f9df8023208e8f14 := __obf_1d199ad45daf2826.Limit.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_1d199ad45daf2826.ByExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_1d199ad45daf2826.ByExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitLimitByExpr(__obf_1d199ad45daf2826)
}

type WindowExpr struct {
	LeftParenPos  Pos
	RightParenPos Pos
	PartitionBy   *PartitionByClause
	OrderBy       *OrderByClause
	Frame         *WindowFrameClause
}

func (__obf_40eb153777c0d5d9 *WindowExpr) Start() Pos {
	return __obf_40eb153777c0d5d9.LeftParenPos
}

func (__obf_40eb153777c0d5d9 *WindowExpr) End() Pos {
	return __obf_40eb153777c0d5d9.RightParenPos
}

func (__obf_40eb153777c0d5d9 *WindowExpr) String() string {
	__obf_53678b5f888f7a09 := make([]string, 0)
	if __obf_40eb153777c0d5d9.PartitionBy != nil {
		__obf_53678b5f888f7a09 = append(__obf_53678b5f888f7a09, __obf_40eb153777c0d5d9.PartitionBy.String())
	}
	if __obf_40eb153777c0d5d9.OrderBy != nil {
		__obf_53678b5f888f7a09 = append(__obf_53678b5f888f7a09, __obf_40eb153777c0d5d9.OrderBy.String())
	}
	if __obf_40eb153777c0d5d9.Frame != nil {
		__obf_53678b5f888f7a09 = append(__obf_53678b5f888f7a09, __obf_40eb153777c0d5d9.Frame.String())
	}

	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteByte('(')
	__obf_81f411180e00afa5.WriteString(strings.Join(__obf_53678b5f888f7a09, " "))
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WindowExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_40eb153777c0d5d9.PartitionBy != nil {
		if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.PartitionBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_40eb153777c0d5d9.OrderBy != nil {
		if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.OrderBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_40eb153777c0d5d9.Frame != nil {
		if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Frame.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitWindowConditionExpr(__obf_40eb153777c0d5d9)
}

type WindowClause struct {
	*WindowExpr

	WindowPos Pos
	Name      *Ident
	AsPos     Pos
}

func (__obf_40eb153777c0d5d9 *WindowClause) Start() Pos {
	return __obf_40eb153777c0d5d9.WindowPos
}

func (__obf_40eb153777c0d5d9 *WindowClause) End() Pos {
	return __obf_40eb153777c0d5d9.WindowExpr.End()
}

func (__obf_40eb153777c0d5d9 *WindowClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("WINDOW ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.Name.String())
	__obf_81f411180e00afa5.WriteString(" AS ")
	__obf_81f411180e00afa5.WriteString(__obf_40eb153777c0d5d9.WindowExpr.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_40eb153777c0d5d9 *WindowClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_40eb153777c0d5d9)
	defer __obf_df30fd40f64e3df6.Leave(__obf_40eb153777c0d5d9)
	if __obf_40eb153777c0d5d9.WindowExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.WindowExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_40eb153777c0d5d9.Name != nil {
		if __obf_f9df8023208e8f14 := __obf_40eb153777c0d5d9.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitWindowExpr(__obf_40eb153777c0d5d9)
}

type WindowFrameClause struct {
	FramePos Pos
	Type     string
	Extend   Expr
}

func (__obf_b3276d904e6fa4bf *WindowFrameClause) Start() Pos {
	return __obf_b3276d904e6fa4bf.FramePos
}

func (__obf_b3276d904e6fa4bf *WindowFrameClause) End() Pos {
	return __obf_b3276d904e6fa4bf.Extend.End()
}

func (__obf_b3276d904e6fa4bf *WindowFrameClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Type)
	__obf_81f411180e00afa5.WriteString(" ")
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Extend.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_b3276d904e6fa4bf *WindowFrameClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Extend.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitWindowFrameExpr(__obf_b3276d904e6fa4bf)
}

type WindowFrameExtendExpr struct {
	Expr Expr
}

func (__obf_b3276d904e6fa4bf *WindowFrameExtendExpr) Start() Pos {
	return __obf_b3276d904e6fa4bf.Expr.Start()
}

func (__obf_b3276d904e6fa4bf *WindowFrameExtendExpr) End() Pos {
	return __obf_b3276d904e6fa4bf.Expr.End()
}

func (__obf_b3276d904e6fa4bf *WindowFrameExtendExpr) String() string {
	return __obf_b3276d904e6fa4bf.Expr.String()
}

func (__obf_b3276d904e6fa4bf *WindowFrameExtendExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitWindowFrameExtendExpr(__obf_b3276d904e6fa4bf)
}

type BetweenClause struct {
	Expr    Expr
	Between Expr
	AndPos  Pos
	And     Expr
}

func (__obf_b3276d904e6fa4bf *BetweenClause) Start() Pos {
	if __obf_b3276d904e6fa4bf.Expr != nil {
		return __obf_b3276d904e6fa4bf.Expr.Start()
	}
	return __obf_b3276d904e6fa4bf.Between.Start()
}

func (__obf_b3276d904e6fa4bf *BetweenClause) End() Pos {
	return __obf_b3276d904e6fa4bf.And.End()
}

func (__obf_b3276d904e6fa4bf *BetweenClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_b3276d904e6fa4bf.Expr != nil {
		__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Expr.String())
	}
	__obf_81f411180e00afa5.WriteString(" BETWEEN ")
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Between.String())
	__obf_81f411180e00afa5.WriteString(" AND ")
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.And.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_b3276d904e6fa4bf *BetweenClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_b3276d904e6fa4bf.Expr != nil {
		if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Between.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.And.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitBetweenClause(__obf_b3276d904e6fa4bf)
}

type WindowFrameCurrentRow struct {
	CurrentPos Pos
	RowEnd     Pos
}

func (__obf_b3276d904e6fa4bf *WindowFrameCurrentRow) Start() Pos {
	return __obf_b3276d904e6fa4bf.CurrentPos
}

func (__obf_b3276d904e6fa4bf *WindowFrameCurrentRow) End() Pos {
	return __obf_b3276d904e6fa4bf.RowEnd
}

func (__obf_b3276d904e6fa4bf *WindowFrameCurrentRow) String() string {
	return "CURRENT ROW"
}

func (__obf_b3276d904e6fa4bf *WindowFrameCurrentRow) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	return __obf_df30fd40f64e3df6.VisitWindowFrameCurrentRow(__obf_b3276d904e6fa4bf)
}

type WindowFrameUnbounded struct {
	UnboundedPos Pos
	UnboundedEnd Pos
	Direction    string
}

func (__obf_b3276d904e6fa4bf *WindowFrameUnbounded) Start() Pos {
	return __obf_b3276d904e6fa4bf.UnboundedPos
}

func (__obf_b3276d904e6fa4bf *WindowFrameUnbounded) End() Pos {
	return __obf_b3276d904e6fa4bf.UnboundedEnd
}

func (__obf_b3276d904e6fa4bf *WindowFrameUnbounded) String() string {
	return "UNBOUNDED " + __obf_b3276d904e6fa4bf.Direction
}

func (__obf_b3276d904e6fa4bf *WindowFrameUnbounded) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	return __obf_df30fd40f64e3df6.VisitWindowFrameUnbounded(__obf_b3276d904e6fa4bf)
}

type WindowFrameNumber struct {
	Number       *NumberLiteral
	UnboundedEnd Pos
	Direction    string
}

func (__obf_b3276d904e6fa4bf *WindowFrameNumber) Start() Pos {
	return __obf_b3276d904e6fa4bf.Number.Start()
}

func (__obf_b3276d904e6fa4bf *WindowFrameNumber) End() Pos {
	return __obf_b3276d904e6fa4bf.UnboundedEnd
}

func (__obf_b3276d904e6fa4bf *WindowFrameNumber) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Number.String())
	__obf_81f411180e00afa5.WriteByte(' ')
	__obf_81f411180e00afa5.WriteString(__obf_b3276d904e6fa4bf.Direction)
	return __obf_81f411180e00afa5.String()
}

func (__obf_b3276d904e6fa4bf *WindowFrameNumber) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Number.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitWindowFrameNumber(__obf_b3276d904e6fa4bf)
}

type ArrayJoinClause struct {
	ArrayPos Pos
	Type     string
	Expr     Expr
}

func (__obf_573ad7930474241c *ArrayJoinClause) Start() Pos {
	return __obf_573ad7930474241c.ArrayPos
}

func (__obf_573ad7930474241c *ArrayJoinClause) End() Pos {
	return __obf_573ad7930474241c.Expr.End()
}

func (__obf_573ad7930474241c *ArrayJoinClause) String() string {
	return __obf_573ad7930474241c.Type + " ARRAY JOIN " + __obf_573ad7930474241c.Expr.String()
}

func (__obf_573ad7930474241c *ArrayJoinClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_573ad7930474241c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_573ad7930474241c)
	if __obf_f9df8023208e8f14 := __obf_573ad7930474241c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitArrayJoinExpr(__obf_573ad7930474241c)
}

type SelectQuery struct {
	SelectPos     Pos
	StatementEnd  Pos
	With          *WithClause
	Top           *TopClause
	HasDistinct   bool
	SelectItems   []*SelectItem
	From          *FromClause
	ArrayJoin     *ArrayJoinClause
	Window        *WindowClause
	Prewhere      *PrewhereClause
	Where         *WhereClause
	GroupBy       *GroupByClause
	WithTotal     bool
	Having        *HavingClause
	OrderBy       *OrderByClause
	LimitBy       *LimitByClause
	Limit         *LimitClause
	Settings      *SettingsClause
	Format        *FormatClause
	UnionAll      *SelectQuery
	UnionDistinct *SelectQuery
	Except        *SelectQuery
}

func (__obf_0c5b8095bb1bcae5 *SelectQuery) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SelectPos
}

func (__obf_0c5b8095bb1bcae5 *SelectQuery) End() Pos {
	return __obf_0c5b8095bb1bcae5.StatementEnd
}

func (__obf_0c5b8095bb1bcae5 *SelectQuery) String() string { // nolint: funlen
	var __obf_81f411180e00afa5 strings.Builder
	if __obf_0c5b8095bb1bcae5.With != nil {
		__obf_81f411180e00afa5.WriteString("WITH")
		for __obf_24e20f5c1f551690, __obf_38af2c8d9b04546c := range __obf_0c5b8095bb1bcae5.With.CTEs {
			__obf_81f411180e00afa5.WriteString(" ")
			__obf_81f411180e00afa5.WriteString(__obf_38af2c8d9b04546c.String())
			if __obf_24e20f5c1f551690 != len(__obf_0c5b8095bb1bcae5.With.CTEs)-1 {
				__obf_81f411180e00afa5.WriteByte(',')
			}
		}
		__obf_81f411180e00afa5.WriteString(" ")
	}
	__obf_81f411180e00afa5.WriteString("SELECT ")
	if __obf_0c5b8095bb1bcae5.HasDistinct {
		__obf_81f411180e00afa5.WriteString("DISTINCT ")
	}
	if __obf_0c5b8095bb1bcae5.Top != nil {
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Top.String())
		__obf_81f411180e00afa5.WriteString(" ")
	}
	for __obf_24e20f5c1f551690, __obf_4308aabfc04bffe5 := range __obf_0c5b8095bb1bcae5.SelectItems {
		__obf_81f411180e00afa5.WriteString(__obf_4308aabfc04bffe5.String())
		if __obf_24e20f5c1f551690 != len(__obf_0c5b8095bb1bcae5.SelectItems)-1 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
	}
	if __obf_0c5b8095bb1bcae5.From != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.From.String())
	}
	if __obf_0c5b8095bb1bcae5.ArrayJoin != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.ArrayJoin.String())
	}
	if __obf_0c5b8095bb1bcae5.Window != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Window.String())
	}
	if __obf_0c5b8095bb1bcae5.Prewhere != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Prewhere.String())
	}
	if __obf_0c5b8095bb1bcae5.Where != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Where.String())
	}
	if __obf_0c5b8095bb1bcae5.GroupBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.GroupBy.String())
	}
	if __obf_0c5b8095bb1bcae5.Having != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Having.String())
	}
	if __obf_0c5b8095bb1bcae5.OrderBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.OrderBy.String())
	}
	if __obf_0c5b8095bb1bcae5.LimitBy != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.LimitBy.String())
	}
	if __obf_0c5b8095bb1bcae5.Limit != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Limit.String())
	}
	if __obf_0c5b8095bb1bcae5.Settings != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Settings.String())
	}
	if __obf_0c5b8095bb1bcae5.Format != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Format.String())
	}
	if __obf_0c5b8095bb1bcae5.UnionAll != nil {
		__obf_81f411180e00afa5.WriteString(" UNION ALL ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.UnionAll.String())
	} else if __obf_0c5b8095bb1bcae5.UnionDistinct != nil {
		__obf_81f411180e00afa5.WriteString(" UNION DISTINCT ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.UnionDistinct.String())
	} else if __obf_0c5b8095bb1bcae5.Except != nil {
		__obf_81f411180e00afa5.WriteString(" EXCEPT ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Except.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SelectQuery) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_0c5b8095bb1bcae5.With != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.With.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Top != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Top.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.SelectItems != nil {
		for _, __obf_38c6c44eb0a21d0d := range __obf_0c5b8095bb1bcae5.SelectItems {
			if __obf_f9df8023208e8f14 := __obf_38c6c44eb0a21d0d.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
				return __obf_f9df8023208e8f14
			}
		}
	}
	if __obf_0c5b8095bb1bcae5.From != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.From.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.ArrayJoin != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.ArrayJoin.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Window != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Window.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Prewhere != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Prewhere.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Where != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Where.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.GroupBy != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.GroupBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Having != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Having.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.OrderBy != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.OrderBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.LimitBy != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.LimitBy.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Limit != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Limit.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Settings != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Settings.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Format != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Format.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.UnionAll != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.UnionAll.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.UnionDistinct != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.UnionDistinct.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_0c5b8095bb1bcae5.Except != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Except.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSelectQuery(__obf_0c5b8095bb1bcae5)
}

type SubQuery struct {
	HasParen bool
	Select   *SelectQuery
}

func (__obf_0c5b8095bb1bcae5 *SubQuery) Start() Pos {
	return __obf_0c5b8095bb1bcae5.Select.Start()
}

func (__obf_0c5b8095bb1bcae5 *SubQuery) End() Pos {
	return __obf_0c5b8095bb1bcae5.Select.End()
}

func (__obf_0c5b8095bb1bcae5 *SubQuery) String() string {
	if __obf_0c5b8095bb1bcae5.HasParen {
		var __obf_81f411180e00afa5 strings.Builder
		__obf_81f411180e00afa5.WriteString("(")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Select.String())
		__obf_81f411180e00afa5.WriteString(")")
		return __obf_81f411180e00afa5.String()
	}
	return __obf_0c5b8095bb1bcae5.Select.String()
}

func (__obf_0c5b8095bb1bcae5 *SubQuery) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_0c5b8095bb1bcae5.Select != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Select.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSubQueryExpr(__obf_0c5b8095bb1bcae5)
}

type NotExpr struct {
	NotPos Pos
	Expr   Expr
}

func (__obf_ba4ac89e1e016a6c *NotExpr) Start() Pos {
	return __obf_ba4ac89e1e016a6c.NotPos
}

func (__obf_ba4ac89e1e016a6c *NotExpr) End() Pos {
	return __obf_ba4ac89e1e016a6c.Expr.End()
}

func (__obf_ba4ac89e1e016a6c *NotExpr) String() string {
	return "NOT " + __obf_ba4ac89e1e016a6c.Expr.String()
}

func (__obf_ba4ac89e1e016a6c *NotExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitNotExpr(__obf_ba4ac89e1e016a6c)
}

type NegateExpr struct {
	NegatePos Pos
	Expr      Expr
}

func (__obf_ba4ac89e1e016a6c *NegateExpr) Start() Pos {
	return __obf_ba4ac89e1e016a6c.NegatePos
}

func (__obf_ba4ac89e1e016a6c *NegateExpr) End() Pos {
	return __obf_ba4ac89e1e016a6c.Expr.End()
}

func (__obf_ba4ac89e1e016a6c *NegateExpr) String() string {
	return "-" + __obf_ba4ac89e1e016a6c.Expr.String()
}

func (__obf_ba4ac89e1e016a6c *NegateExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitNegateExpr(__obf_ba4ac89e1e016a6c)
}

type GlobalInOperation struct {
	GlobalPos Pos
	Expr      Expr
}

func (__obf_cb1f4bf8e9af4594 *GlobalInOperation) Start() Pos {
	return __obf_cb1f4bf8e9af4594.GlobalPos
}

func (__obf_cb1f4bf8e9af4594 *GlobalInOperation) End() Pos {
	return __obf_cb1f4bf8e9af4594.Expr.End()
}

func (__obf_cb1f4bf8e9af4594 *GlobalInOperation) String() string {
	return "GLOBAL " + __obf_cb1f4bf8e9af4594.Expr.String()
}

func (__obf_cb1f4bf8e9af4594 *GlobalInOperation) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_cb1f4bf8e9af4594)
	defer __obf_df30fd40f64e3df6.Leave(__obf_cb1f4bf8e9af4594)
	if __obf_f9df8023208e8f14 := __obf_cb1f4bf8e9af4594.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitGlobalInExpr(__obf_cb1f4bf8e9af4594)
}

type ExtractExpr struct {
	ExtractPos Pos
	Interval   *Ident
	FromPos    Pos
	FromExpr   Expr
}

func (__obf_76a7b9ee242f4947 *ExtractExpr) Start() Pos {
	return __obf_76a7b9ee242f4947.ExtractPos
}

func (__obf_76a7b9ee242f4947 *ExtractExpr) End() Pos {
	return __obf_76a7b9ee242f4947.FromExpr.End()
}

func (__obf_76a7b9ee242f4947 *ExtractExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("EXTRACT(")
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Interval.String())
	__obf_81f411180e00afa5.WriteString(" FROM ")
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.FromExpr.String())
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_76a7b9ee242f4947 *ExtractExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_76a7b9ee242f4947)
	defer __obf_df30fd40f64e3df6.Leave(__obf_76a7b9ee242f4947)
	if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.FromExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitExtractExpr(__obf_76a7b9ee242f4947)
}

type DropDatabase struct {
	DropPos      Pos
	StatementEnd Pos
	Name         *Ident
	IfExists     bool
	OnCluster    *ClusterClause
}

func (__obf_f3ed0fa512aa747a *DropDatabase) Start() Pos {
	return __obf_f3ed0fa512aa747a.DropPos
}

func (__obf_f3ed0fa512aa747a *DropDatabase) End() Pos {
	return __obf_f3ed0fa512aa747a.StatementEnd
}

func (__obf_f3ed0fa512aa747a *DropDatabase) Type() string {
	return "DATABASE"
}

func (__obf_f3ed0fa512aa747a *DropDatabase) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP DATABASE ")
	if __obf_f3ed0fa512aa747a.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.Name.String())
	if __obf_f3ed0fa512aa747a.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.OnCluster.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DropDatabase) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f3ed0fa512aa747a.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitDropDatabase(__obf_f3ed0fa512aa747a)
}

type DropStmt struct {
	DropPos      Pos
	StatementEnd Pos

	DropTarget  string
	Name        *TableIdentifier
	IfExists    bool
	OnCluster   *ClusterClause
	IsTemporary bool
	Modifier    string
}

func (__obf_f3ed0fa512aa747a *DropStmt) Start() Pos {
	return __obf_f3ed0fa512aa747a.DropPos
}

func (__obf_f3ed0fa512aa747a *DropStmt) End() Pos {
	return __obf_f3ed0fa512aa747a.StatementEnd
}

func (__obf_f3ed0fa512aa747a *DropStmt) Type() string {
	return "DROP " + __obf_f3ed0fa512aa747a.DropTarget
}

func (__obf_f3ed0fa512aa747a *DropStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP ")
	if __obf_f3ed0fa512aa747a.IsTemporary {
		__obf_81f411180e00afa5.WriteString("TEMPORARY ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.DropTarget + " ")
	if __obf_f3ed0fa512aa747a.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.Name.String())
	if __obf_f3ed0fa512aa747a.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.OnCluster.String())
	}
	if len(__obf_f3ed0fa512aa747a.Modifier) != 0 {
		__obf_81f411180e00afa5.WriteString(" " + __obf_f3ed0fa512aa747a.Modifier)
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DropStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f3ed0fa512aa747a.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitDropStmt(__obf_f3ed0fa512aa747a)

}

type DropUserOrRole struct {
	DropPos      Pos
	Target       string
	StatementEnd Pos
	Names        []*RoleName
	IfExists     bool
	Modifier     string
	From         *Ident
}

func (__obf_f3ed0fa512aa747a *DropUserOrRole) Start() Pos {
	return __obf_f3ed0fa512aa747a.DropPos
}

func (__obf_f3ed0fa512aa747a *DropUserOrRole) End() Pos {
	return __obf_f3ed0fa512aa747a.StatementEnd
}

func (__obf_f3ed0fa512aa747a *DropUserOrRole) Type() string {
	return __obf_f3ed0fa512aa747a.Target
}

func (__obf_f3ed0fa512aa747a *DropUserOrRole) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DROP " + __obf_f3ed0fa512aa747a.Target + " ")
	if __obf_f3ed0fa512aa747a.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	for __obf_24e20f5c1f551690, __obf_90fcaf5938886ced := range __obf_f3ed0fa512aa747a.Names {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_90fcaf5938886ced.String())
	}
	if len(__obf_f3ed0fa512aa747a.Modifier) != 0 {
		__obf_81f411180e00afa5.WriteString(" " + __obf_f3ed0fa512aa747a.Modifier)
	}
	if __obf_f3ed0fa512aa747a.From != nil {
		__obf_81f411180e00afa5.WriteString(" FROM ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.From.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DropUserOrRole) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	for _, __obf_90fcaf5938886ced := range __obf_f3ed0fa512aa747a.Names {
		if __obf_f9df8023208e8f14 := __obf_90fcaf5938886ced.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f3ed0fa512aa747a.From != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.From.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitDropUserOrRole(__obf_f3ed0fa512aa747a)
}

type UseStmt struct {
	UsePos       Pos
	StatementEnd Pos
	Database     *Ident
}

func (__obf_7b2e15a5ad03d9bd *UseStmt) Start() Pos {
	return __obf_7b2e15a5ad03d9bd.UsePos
}

func (__obf_7b2e15a5ad03d9bd *UseStmt) End() Pos {
	return __obf_7b2e15a5ad03d9bd.Database.End()
}

func (__obf_7b2e15a5ad03d9bd *UseStmt) String() string {
	return "USE " + __obf_7b2e15a5ad03d9bd.Database.String()
}

func (__obf_7b2e15a5ad03d9bd *UseStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_7b2e15a5ad03d9bd)
	defer __obf_df30fd40f64e3df6.Leave(__obf_7b2e15a5ad03d9bd)
	if __obf_f9df8023208e8f14 := __obf_7b2e15a5ad03d9bd.Database.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitUseExpr(__obf_7b2e15a5ad03d9bd)
}

type CTEStmt struct {
	CTEPos        Pos
	Expr          Expr
	Alias         Expr
	ColumnAliases []*Ident
}

func (__obf_aa8130793a1a40bc *CTEStmt) Start() Pos {
	return __obf_aa8130793a1a40bc.CTEPos
}

func (__obf_aa8130793a1a40bc *CTEStmt) End() Pos {
	return __obf_aa8130793a1a40bc.Expr.End()
}

func (__obf_aa8130793a1a40bc *CTEStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Expr.String())
	__obf_81f411180e00afa5.WriteString(" AS ")
	if __obf_aa8130793a1a40bc.Alias != nil {
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Alias.String())
	}
	if len(__obf_aa8130793a1a40bc.ColumnAliases) > 0 {
		__obf_81f411180e00afa5.WriteString(" (")
		for __obf_24e20f5c1f551690, __obf_d48d0df200f0f844 := range __obf_aa8130793a1a40bc.ColumnAliases {
			if __obf_24e20f5c1f551690 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_d48d0df200f0f844.String())
		}
		__obf_81f411180e00afa5.WriteString(")")
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CTEStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Alias.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for _, __obf_d48d0df200f0f844 := range __obf_aa8130793a1a40bc.ColumnAliases {
		if __obf_f9df8023208e8f14 := __obf_d48d0df200f0f844.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCTEExpr(__obf_aa8130793a1a40bc)
}

type SetStmt struct {
	SetPos   Pos
	Settings *SettingsClause
}

func (__obf_0c5b8095bb1bcae5 *SetStmt) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SetPos
}

func (__obf_0c5b8095bb1bcae5 *SetStmt) End() Pos {
	return __obf_0c5b8095bb1bcae5.Settings.End()
}

func (__obf_0c5b8095bb1bcae5 *SetStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("SET ")
	for __obf_24e20f5c1f551690, __obf_38c6c44eb0a21d0d := range __obf_0c5b8095bb1bcae5.Settings.Items {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_38c6c44eb0a21d0d.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SetStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Settings.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitSetExpr(__obf_0c5b8095bb1bcae5)
}

type FormatClause struct {
	FormatPos Pos
	Format    *Ident
}

func (__obf_b3276d904e6fa4bf *FormatClause) Start() Pos {
	return __obf_b3276d904e6fa4bf.FormatPos
}

func (__obf_b3276d904e6fa4bf *FormatClause) End() Pos {
	return __obf_b3276d904e6fa4bf.Format.End()
}

func (__obf_b3276d904e6fa4bf *FormatClause) String() string {
	return "FORMAT " + __obf_b3276d904e6fa4bf.Format.String()
}

func (__obf_b3276d904e6fa4bf *FormatClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_b3276d904e6fa4bf)
	defer __obf_df30fd40f64e3df6.Leave(__obf_b3276d904e6fa4bf)
	if __obf_f9df8023208e8f14 := __obf_b3276d904e6fa4bf.Format.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitFormatExpr(__obf_b3276d904e6fa4bf)
}

type OptimizeStmt struct {
	OptimizePos  Pos
	StatementEnd Pos
	Table        *TableIdentifier
	OnCluster    *ClusterClause
	Partition    *PartitionClause
	HasFinal     bool
	Deduplicate  *DeduplicateClause
}

func (__obf_c9a698edfa647e78 *OptimizeStmt) Start() Pos {
	return __obf_c9a698edfa647e78.OptimizePos
}

func (__obf_c9a698edfa647e78 *OptimizeStmt) End() Pos {
	return __obf_c9a698edfa647e78.StatementEnd
}

func (__obf_c9a698edfa647e78 *OptimizeStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("OPTIMIZE TABLE ")
	__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Table.String())
	if __obf_c9a698edfa647e78.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.OnCluster.String())
	}
	if __obf_c9a698edfa647e78.Partition != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Partition.String())
	}
	if __obf_c9a698edfa647e78.HasFinal {
		__obf_81f411180e00afa5.WriteString(" FINAL")
	}
	if __obf_c9a698edfa647e78.Deduplicate != nil {
		__obf_81f411180e00afa5.WriteString(__obf_c9a698edfa647e78.Deduplicate.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_c9a698edfa647e78 *OptimizeStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_c9a698edfa647e78)
	defer __obf_df30fd40f64e3df6.Leave(__obf_c9a698edfa647e78)
	if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_c9a698edfa647e78.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_c9a698edfa647e78.Partition != nil {
		if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_c9a698edfa647e78.Deduplicate != nil {
		if __obf_f9df8023208e8f14 := __obf_c9a698edfa647e78.Deduplicate.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitOptimizeExpr(__obf_c9a698edfa647e78)
}

type DeduplicateClause struct {
	DeduplicatePos Pos
	By             *ColumnExprList
	Except         *ColumnExprList
}

func (__obf_f3ed0fa512aa747a *DeduplicateClause) Start() Pos {
	return __obf_f3ed0fa512aa747a.DeduplicatePos
}

func (__obf_f3ed0fa512aa747a *DeduplicateClause) End() Pos {
	if __obf_f3ed0fa512aa747a.By != nil {
		return __obf_f3ed0fa512aa747a.By.End()
	} else if __obf_f3ed0fa512aa747a.Except != nil {
		return __obf_f3ed0fa512aa747a.Except.End()
	}
	return __obf_f3ed0fa512aa747a.DeduplicatePos + Pos(len(KeywordDeduplicate))
}

func (__obf_f3ed0fa512aa747a *DeduplicateClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(" DEDUPLICATE")
	if __obf_f3ed0fa512aa747a.By != nil {
		__obf_81f411180e00afa5.WriteString(" BY ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.By.String())
	}
	if __obf_f3ed0fa512aa747a.Except != nil {
		__obf_81f411180e00afa5.WriteString(" EXCEPT ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.Except.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DeduplicateClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	if __obf_f3ed0fa512aa747a.By != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.By.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f3ed0fa512aa747a.Except != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.Except.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitDeduplicateExpr(__obf_f3ed0fa512aa747a)
}

type SystemStmt struct {
	SystemPos Pos
	Expr      Expr
}

func (__obf_0c5b8095bb1bcae5 *SystemStmt) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SystemPos
}

func (__obf_0c5b8095bb1bcae5 *SystemStmt) End() Pos {
	return __obf_0c5b8095bb1bcae5.Expr.End()
}

func (__obf_0c5b8095bb1bcae5 *SystemStmt) String() string {
	return "SYSTEM " + __obf_0c5b8095bb1bcae5.Expr.String()
}

func (__obf_0c5b8095bb1bcae5 *SystemStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitSystemExpr(__obf_0c5b8095bb1bcae5)
}

type SystemFlushExpr struct {
	FlushPos     Pos
	StatementEnd Pos
	Logs         bool
	Distributed  *TableIdentifier
}

func (__obf_0c5b8095bb1bcae5 *SystemFlushExpr) Start() Pos {
	return __obf_0c5b8095bb1bcae5.FlushPos
}

func (__obf_0c5b8095bb1bcae5 *SystemFlushExpr) End() Pos {
	return __obf_0c5b8095bb1bcae5.StatementEnd
}

func (__obf_0c5b8095bb1bcae5 *SystemFlushExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("FLUSH ")
	if __obf_0c5b8095bb1bcae5.Logs {
		__obf_81f411180e00afa5.WriteString("LOGS")
	} else {
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Distributed.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SystemFlushExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_0c5b8095bb1bcae5.Distributed != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Distributed.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSystemFlushExpr(__obf_0c5b8095bb1bcae5)
}

type SystemReloadExpr struct {
	ReloadPos    Pos
	StatementEnd Pos
	Dictionary   *TableIdentifier
	Type         string
}

func (__obf_0c5b8095bb1bcae5 *SystemReloadExpr) Start() Pos {
	return __obf_0c5b8095bb1bcae5.ReloadPos
}

func (__obf_0c5b8095bb1bcae5 *SystemReloadExpr) End() Pos {
	return __obf_0c5b8095bb1bcae5.StatementEnd
}

func (__obf_0c5b8095bb1bcae5 *SystemReloadExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("RELOAD ")
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Type)
	if __obf_0c5b8095bb1bcae5.Dictionary != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Dictionary.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SystemReloadExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_0c5b8095bb1bcae5.Dictionary != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Dictionary.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSystemReloadExpr(__obf_0c5b8095bb1bcae5)
}

type SystemSyncExpr struct {
	SyncPos Pos
	Cluster *TableIdentifier
}

func (__obf_0c5b8095bb1bcae5 *SystemSyncExpr) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SyncPos
}

func (__obf_0c5b8095bb1bcae5 *SystemSyncExpr) End() Pos {
	return __obf_0c5b8095bb1bcae5.Cluster.End()
}

func (__obf_0c5b8095bb1bcae5 *SystemSyncExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("SYNC ")
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Cluster.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SystemSyncExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Cluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitSystemSyncExpr(__obf_0c5b8095bb1bcae5)
}

type SystemCtrlExpr struct {
	CtrlPos      Pos
	StatementEnd Pos
	Command      string // START, STOP
	Type         string // REPLICATED, DISTRIBUTED
	Cluster      *TableIdentifier
}

func (__obf_0c5b8095bb1bcae5 *SystemCtrlExpr) Start() Pos {
	return __obf_0c5b8095bb1bcae5.CtrlPos
}

func (__obf_0c5b8095bb1bcae5 *SystemCtrlExpr) End() Pos {
	return __obf_0c5b8095bb1bcae5.StatementEnd
}

func (__obf_0c5b8095bb1bcae5 *SystemCtrlExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Command)
	__obf_81f411180e00afa5.WriteByte(' ')
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Type)
	if __obf_0c5b8095bb1bcae5.Cluster != nil {
		__obf_81f411180e00afa5.WriteByte(' ')
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Cluster.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SystemCtrlExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_0c5b8095bb1bcae5.Cluster != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Cluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSystemCtrlExpr(__obf_0c5b8095bb1bcae5)
}

type SystemDropExpr struct {
	DropPos      Pos
	StatementEnd Pos
	Type         string
}

func (__obf_0c5b8095bb1bcae5 *SystemDropExpr) Start() Pos {
	return __obf_0c5b8095bb1bcae5.DropPos
}

func (__obf_0c5b8095bb1bcae5 *SystemDropExpr) End() Pos {
	return __obf_0c5b8095bb1bcae5.StatementEnd
}

func (__obf_0c5b8095bb1bcae5 *SystemDropExpr) String() string {
	return "DROP " + __obf_0c5b8095bb1bcae5.Type
}

func (__obf_0c5b8095bb1bcae5 *SystemDropExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	return __obf_df30fd40f64e3df6.VisitSystemDropExpr(__obf_0c5b8095bb1bcae5)
}

type TruncateTable struct {
	TruncatePos  Pos
	StatementEnd Pos
	IsTemporary  bool
	IfExists     bool
	Name         *TableIdentifier
	OnCluster    *ClusterClause
}

func (__obf_53d0a43f0057ca12 *TruncateTable) Start() Pos {
	return __obf_53d0a43f0057ca12.TruncatePos
}

func (__obf_53d0a43f0057ca12 *TruncateTable) End() Pos {
	return __obf_53d0a43f0057ca12.StatementEnd
}

func (__obf_53d0a43f0057ca12 *TruncateTable) Type() string {
	return "TRUNCATE TABLE"
}

func (__obf_53d0a43f0057ca12 *TruncateTable) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("TRUNCATE ")
	if __obf_53d0a43f0057ca12.IsTemporary {
		__obf_81f411180e00afa5.WriteString("TEMPORARY ")
	}
	__obf_81f411180e00afa5.WriteString("TABLE ")
	if __obf_53d0a43f0057ca12.IfExists {
		__obf_81f411180e00afa5.WriteString("IF EXISTS ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.Name.String())
	if __obf_53d0a43f0057ca12.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_53d0a43f0057ca12.OnCluster.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_53d0a43f0057ca12 *TruncateTable) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_53d0a43f0057ca12)
	defer __obf_df30fd40f64e3df6.Leave(__obf_53d0a43f0057ca12)
	if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.Name.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_53d0a43f0057ca12.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_53d0a43f0057ca12.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitTruncateTable(__obf_53d0a43f0057ca12)
}

type SampleClause struct {
	SamplePos Pos
	Ratio     *RatioExpr
	Offset    *RatioExpr
}

func (__obf_0c5b8095bb1bcae5 *SampleClause) Start() Pos {
	return __obf_0c5b8095bb1bcae5.SamplePos
}

func (__obf_0c5b8095bb1bcae5 *SampleClause) End() Pos {
	if __obf_0c5b8095bb1bcae5.Offset != nil {
		return __obf_0c5b8095bb1bcae5.Offset.End()
	}
	return __obf_0c5b8095bb1bcae5.Ratio.End()
}

func (__obf_0c5b8095bb1bcae5 *SampleClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("SAMPLE ")
	__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Ratio.String())
	if __obf_0c5b8095bb1bcae5.Offset != nil {
		__obf_81f411180e00afa5.WriteString(" OFFSET ")
		__obf_81f411180e00afa5.WriteString(__obf_0c5b8095bb1bcae5.Offset.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_0c5b8095bb1bcae5 *SampleClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_0c5b8095bb1bcae5)
	defer __obf_df30fd40f64e3df6.Leave(__obf_0c5b8095bb1bcae5)
	if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Ratio.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_0c5b8095bb1bcae5.Offset != nil {
		if __obf_f9df8023208e8f14 := __obf_0c5b8095bb1bcae5.Offset.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitSampleRatioExpr(__obf_0c5b8095bb1bcae5)
}

type DeleteClause struct {
	DeletePos Pos
	Table     *TableIdentifier
	OnCluster *ClusterClause
	WhereExpr Expr
}

func (__obf_f3ed0fa512aa747a *DeleteClause) Start() Pos {
	return __obf_f3ed0fa512aa747a.DeletePos
}

func (__obf_f3ed0fa512aa747a *DeleteClause) End() Pos {
	return __obf_f3ed0fa512aa747a.WhereExpr.End()
}

func (__obf_f3ed0fa512aa747a *DeleteClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("DELETE FROM ")
	__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.Table.String())
	if __obf_f3ed0fa512aa747a.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.OnCluster.String())
	}
	if __obf_f3ed0fa512aa747a.WhereExpr != nil {
		__obf_81f411180e00afa5.WriteString(" WHERE ")
		__obf_81f411180e00afa5.WriteString(__obf_f3ed0fa512aa747a.WhereExpr.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_f3ed0fa512aa747a *DeleteClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_f3ed0fa512aa747a)
	defer __obf_df30fd40f64e3df6.Leave(__obf_f3ed0fa512aa747a)
	if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_f3ed0fa512aa747a.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f3ed0fa512aa747a.WhereExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_f3ed0fa512aa747a.WhereExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitDeleteFromExpr(__obf_f3ed0fa512aa747a)
}

type ColumnNamesExpr struct {
	LeftParenPos  Pos
	RightParenPos Pos
	ColumnNames   []NestedIdentifier
}

func (__obf_aa8130793a1a40bc *ColumnNamesExpr) Start() Pos {
	return __obf_aa8130793a1a40bc.LeftParenPos
}

func (__obf_aa8130793a1a40bc *ColumnNamesExpr) End() Pos {
	return __obf_aa8130793a1a40bc.RightParenPos
}

func (__obf_aa8130793a1a40bc *ColumnNamesExpr) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_45b9c150b55fd597 := range __obf_aa8130793a1a40bc.ColumnNames {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_45b9c150b55fd597.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *ColumnNamesExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	for __obf_24e20f5c1f551690 := range __obf_aa8130793a1a40bc.ColumnNames {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.ColumnNames[__obf_24e20f5c1f551690].Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitColumnNamesExpr(__obf_aa8130793a1a40bc)
}

type AssignmentValues struct {
	LeftParenPos  Pos
	RightParenPos Pos
	Values        []Expr
}

func (__obf_fb0bdfb74e31212e *AssignmentValues) Start() Pos {
	return __obf_fb0bdfb74e31212e.LeftParenPos
}

func (__obf_fb0bdfb74e31212e *AssignmentValues) End() Pos {
	return __obf_fb0bdfb74e31212e.RightParenPos
}

func (__obf_fb0bdfb74e31212e *AssignmentValues) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteByte('(')
	for __obf_24e20f5c1f551690, __obf_50a706eded5ff2cb := range __obf_fb0bdfb74e31212e.Values {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_50a706eded5ff2cb.String())
	}
	__obf_81f411180e00afa5.WriteByte(')')
	return __obf_81f411180e00afa5.String()
}

func (__obf_fb0bdfb74e31212e *AssignmentValues) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_fb0bdfb74e31212e)
	defer __obf_df30fd40f64e3df6.Leave(__obf_fb0bdfb74e31212e)
	for _, __obf_50a706eded5ff2cb := range __obf_fb0bdfb74e31212e.Values {
		if __obf_f9df8023208e8f14 := __obf_50a706eded5ff2cb.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitValuesExpr(__obf_fb0bdfb74e31212e)
}

type InsertStmt struct {
	InsertPos       Pos
	Format          *FormatClause
	HasTableKeyword bool
	Table           Expr
	ColumnNames     *ColumnNamesExpr
	Values          []*AssignmentValues
	SelectExpr      *SelectQuery
}

func (__obf_24e20f5c1f551690 *InsertStmt) Start() Pos {
	return __obf_24e20f5c1f551690.InsertPos
}

func (__obf_24e20f5c1f551690 *InsertStmt) End() Pos {
	if __obf_24e20f5c1f551690.SelectExpr != nil {
		return __obf_24e20f5c1f551690.SelectExpr.End()
	}
	return __obf_24e20f5c1f551690.Values[len(__obf_24e20f5c1f551690.Values)-1].End()
}

func (__obf_24e20f5c1f551690 *InsertStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("INSERT INTO ")
	if __obf_24e20f5c1f551690.HasTableKeyword {
		__obf_81f411180e00afa5.WriteString("TABLE ")
	}
	__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.Table.String())
	if __obf_24e20f5c1f551690.ColumnNames != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.ColumnNames.String())
	}
	if __obf_24e20f5c1f551690.Format != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.Format.String())
	}

	if __obf_24e20f5c1f551690.SelectExpr != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_24e20f5c1f551690.SelectExpr.String())
	} else if len(__obf_24e20f5c1f551690.Values) > 0 {
		__obf_81f411180e00afa5.WriteString(" VALUES ")
		for __obf_43c5af23a40588a8, __obf_50a706eded5ff2cb := range __obf_24e20f5c1f551690.Values {
			if __obf_43c5af23a40588a8 > 0 {
				__obf_81f411180e00afa5.WriteString(", ")
			}
			__obf_81f411180e00afa5.WriteString(__obf_50a706eded5ff2cb.String())
		}
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_24e20f5c1f551690 *InsertStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_24e20f5c1f551690)
	defer __obf_df30fd40f64e3df6.Leave(__obf_24e20f5c1f551690)
	if __obf_24e20f5c1f551690.Format != nil {
		if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.Format.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_24e20f5c1f551690.ColumnNames != nil {
		if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.ColumnNames.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_50a706eded5ff2cb := range __obf_24e20f5c1f551690.Values {
		if __obf_f9df8023208e8f14 := __obf_50a706eded5ff2cb.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_24e20f5c1f551690.SelectExpr != nil {
		if __obf_f9df8023208e8f14 := __obf_24e20f5c1f551690.SelectExpr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitInsertExpr(__obf_24e20f5c1f551690)
}

type CheckStmt struct {
	CheckPos  Pos
	Table     *TableIdentifier
	Partition *PartitionClause
}

func (__obf_aa8130793a1a40bc *CheckStmt) Start() Pos {
	return __obf_aa8130793a1a40bc.CheckPos
}

func (__obf_aa8130793a1a40bc *CheckStmt) End() Pos {
	return __obf_aa8130793a1a40bc.Partition.End()
}

func (__obf_aa8130793a1a40bc *CheckStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("CHECK TABLE ")
	__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Table.String())
	if __obf_aa8130793a1a40bc.Partition != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_aa8130793a1a40bc.Partition.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_aa8130793a1a40bc *CheckStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_aa8130793a1a40bc)
	defer __obf_df30fd40f64e3df6.Leave(__obf_aa8130793a1a40bc)
	if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Table.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	if __obf_aa8130793a1a40bc.Partition != nil {
		if __obf_f9df8023208e8f14 := __obf_aa8130793a1a40bc.Partition.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitCheckExpr(__obf_aa8130793a1a40bc)
}

type UnaryExpr struct {
	UnaryPos Pos
	Kind     TokenKind
	Expr     Expr
}

func (__obf_ba4ac89e1e016a6c *UnaryExpr) Start() Pos {
	return __obf_ba4ac89e1e016a6c.UnaryPos
}

func (__obf_ba4ac89e1e016a6c *UnaryExpr) End() Pos {
	return __obf_ba4ac89e1e016a6c.Expr.End()
}

func (__obf_ba4ac89e1e016a6c *UnaryExpr) String() string {
	return string(__obf_ba4ac89e1e016a6c.Kind) + " " + __obf_ba4ac89e1e016a6c.Expr.String()
}

func (__obf_ba4ac89e1e016a6c *UnaryExpr) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_ba4ac89e1e016a6c)
	defer __obf_df30fd40f64e3df6.Leave(__obf_ba4ac89e1e016a6c)
	if __obf_f9df8023208e8f14 := __obf_ba4ac89e1e016a6c.Expr.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitUnaryExpr(__obf_ba4ac89e1e016a6c)
}

type RenameStmt struct {
	RenamePos    Pos
	StatementEnd Pos

	RenameTarget   string
	TargetPairList []*TargetPair
	OnCluster      *ClusterClause
}

func (__obf_43388c257a6fdab3 *RenameStmt) Start() Pos {
	return __obf_43388c257a6fdab3.RenamePos
}

func (__obf_43388c257a6fdab3 *RenameStmt) End() Pos {
	return __obf_43388c257a6fdab3.StatementEnd
}

func (__obf_43388c257a6fdab3 *RenameStmt) Type() string {
	return "RENAME " + __obf_43388c257a6fdab3.RenameTarget
}

func (__obf_43388c257a6fdab3 *RenameStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("RENAME " + __obf_43388c257a6fdab3.RenameTarget + " ")
	for __obf_24e20f5c1f551690, __obf_d0c8fc46637354ba := range __obf_43388c257a6fdab3.TargetPairList {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_d0c8fc46637354ba.Old.String())
		__obf_81f411180e00afa5.WriteString(" TO ")
		__obf_81f411180e00afa5.WriteString(__obf_d0c8fc46637354ba.New.String())
	}
	if __obf_43388c257a6fdab3.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_43388c257a6fdab3.OnCluster.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_43388c257a6fdab3 *RenameStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_43388c257a6fdab3)
	defer __obf_df30fd40f64e3df6.Leave(__obf_43388c257a6fdab3)
	for _, __obf_d0c8fc46637354ba := range __obf_43388c257a6fdab3.TargetPairList {
		if __obf_f9df8023208e8f14 := __obf_d0c8fc46637354ba.Old.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
		if __obf_f9df8023208e8f14 := __obf_d0c8fc46637354ba.New.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_43388c257a6fdab3.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_43388c257a6fdab3.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitRenameStmt(__obf_43388c257a6fdab3)
}

type TargetPair struct {
	Old *TableIdentifier
	New *TableIdentifier
}

func (__obf_53d0a43f0057ca12 *TargetPair) Start() Pos {
	return __obf_53d0a43f0057ca12.Old.Start()
}

func (__obf_53d0a43f0057ca12 *TargetPair) End() Pos {
	return __obf_53d0a43f0057ca12.New.End()
}

func (__obf_53d0a43f0057ca12 *TargetPair) String() string {
	return __obf_53d0a43f0057ca12.Old.String() + " TO " + __obf_53d0a43f0057ca12.New.String()
}

type ExplainStmt struct {
	ExplainPos Pos
	Type       string
	Statement  Expr
}

func (__obf_76a7b9ee242f4947 *ExplainStmt) Start() Pos {
	return __obf_76a7b9ee242f4947.ExplainPos
}

func (__obf_76a7b9ee242f4947 *ExplainStmt) End() Pos {
	return __obf_76a7b9ee242f4947.Statement.End()
}

func (__obf_76a7b9ee242f4947 *ExplainStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("EXPLAIN ")
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Type)
	__obf_81f411180e00afa5.WriteByte(' ')
	__obf_81f411180e00afa5.WriteString(__obf_76a7b9ee242f4947.Statement.String())
	return __obf_81f411180e00afa5.String()
}

func (__obf_76a7b9ee242f4947 *ExplainStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_76a7b9ee242f4947)
	defer __obf_df30fd40f64e3df6.Leave(__obf_76a7b9ee242f4947)
	if __obf_f9df8023208e8f14 := __obf_76a7b9ee242f4947.Statement.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	return __obf_df30fd40f64e3df6.VisitExplainExpr(__obf_76a7b9ee242f4947)
}

type PrivilegeClause struct {
	PrivilegePos Pos
	PrivilegeEnd Pos
	Keywords     []string
	Params       *ParamExprList
}

func (__obf_6c08726dd835665f *PrivilegeClause) Start() Pos {
	return __obf_6c08726dd835665f.PrivilegePos
}

func (__obf_6c08726dd835665f *PrivilegeClause) End() Pos {
	return __obf_6c08726dd835665f.PrivilegeEnd
}

func (__obf_6c08726dd835665f *PrivilegeClause) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	for __obf_24e20f5c1f551690, __obf_6faea1d9e070bb23 := range __obf_6c08726dd835665f.Keywords {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteByte(' ')
		}
		__obf_81f411180e00afa5.WriteString(__obf_6faea1d9e070bb23)
	}
	if __obf_6c08726dd835665f.Params != nil {
		__obf_81f411180e00afa5.WriteString(__obf_6c08726dd835665f.Params.String())
	}
	return __obf_81f411180e00afa5.String()
}

func (__obf_6c08726dd835665f *PrivilegeClause) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_6c08726dd835665f)
	defer __obf_df30fd40f64e3df6.Leave(__obf_6c08726dd835665f)
	if __obf_6c08726dd835665f.Params != nil {
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.Params.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitPrivilegeExpr(__obf_6c08726dd835665f)
}

type GrantPrivilegeStmt struct {
	GrantPos     Pos
	StatementEnd Pos
	OnCluster    *ClusterClause
	Privileges   []*PrivilegeClause
	On           *TableIdentifier
	To           []*Ident
	WithOptions  []string
}

func (__obf_cb1f4bf8e9af4594 *GrantPrivilegeStmt) Start() Pos {
	return __obf_cb1f4bf8e9af4594.GrantPos
}

func (__obf_cb1f4bf8e9af4594 *GrantPrivilegeStmt) End() Pos {
	return __obf_cb1f4bf8e9af4594.StatementEnd
}

func (__obf_cb1f4bf8e9af4594 *GrantPrivilegeStmt) Type() string {
	return "GRANT PRIVILEGE"
}

func (__obf_cb1f4bf8e9af4594 *GrantPrivilegeStmt) String() string {
	var __obf_81f411180e00afa5 strings.Builder
	__obf_81f411180e00afa5.WriteString("GRANT ")
	if __obf_cb1f4bf8e9af4594.OnCluster != nil {
		__obf_81f411180e00afa5.WriteString(" ")
		__obf_81f411180e00afa5.WriteString(__obf_cb1f4bf8e9af4594.OnCluster.String())
	}
	for __obf_24e20f5c1f551690, __obf_3756ba103416e411 := range __obf_cb1f4bf8e9af4594.Privileges {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_3756ba103416e411.String())
	}
	__obf_81f411180e00afa5.WriteString(" ON ")
	__obf_81f411180e00afa5.WriteString(__obf_cb1f4bf8e9af4594.On.String())
	__obf_81f411180e00afa5.WriteString(" TO ")
	for __obf_24e20f5c1f551690, __obf_1d493f6f83812da2 := range __obf_cb1f4bf8e9af4594.To {
		if __obf_24e20f5c1f551690 > 0 {
			__obf_81f411180e00afa5.WriteString(", ")
		}
		__obf_81f411180e00afa5.WriteString(__obf_1d493f6f83812da2.String())
	}
	for _, __obf_254a9a40989ac428 := range __obf_cb1f4bf8e9af4594.WithOptions {
		__obf_81f411180e00afa5.WriteString(" WITH " + __obf_254a9a40989ac428 + " OPTION")
	}

	return __obf_81f411180e00afa5.String()
}

func (__obf_cb1f4bf8e9af4594 *GrantPrivilegeStmt) Accept(__obf_df30fd40f64e3df6 ASTVisitor) error {
	__obf_df30fd40f64e3df6.Enter(__obf_cb1f4bf8e9af4594)
	defer __obf_df30fd40f64e3df6.Leave(__obf_cb1f4bf8e9af4594)
	if __obf_cb1f4bf8e9af4594.OnCluster != nil {
		if __obf_f9df8023208e8f14 := __obf_cb1f4bf8e9af4594.OnCluster.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	for _, __obf_3756ba103416e411 := range __obf_cb1f4bf8e9af4594.Privileges {
		if __obf_f9df8023208e8f14 := __obf_3756ba103416e411.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	if __obf_f9df8023208e8f14 := __obf_cb1f4bf8e9af4594.On.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
		return __obf_f9df8023208e8f14
	}
	for _, __obf_1d493f6f83812da2 := range __obf_cb1f4bf8e9af4594.To {
		if __obf_f9df8023208e8f14 := __obf_1d493f6f83812da2.Accept(__obf_df30fd40f64e3df6); __obf_f9df8023208e8f14 != nil {
			return __obf_f9df8023208e8f14
		}
	}
	return __obf_df30fd40f64e3df6.VisitGrantPrivilegeExpr(__obf_cb1f4bf8e9af4594)
}
