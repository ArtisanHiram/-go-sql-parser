package __obf_5c48c36c492a1059

type ASTVisitor interface {
	VisitCTEExpr(__obf_59d5298954456b06 *CTEStmt) error
	VisitOperationExpr(__obf_59d5298954456b06 *OperationExpr) error
	VisitTernaryExpr(__obf_59d5298954456b06 *TernaryOperation) error
	VisitBinaryExpr(__obf_59d5298954456b06 *BinaryOperation) error
	VisitIndexOperation(__obf_59d5298954456b06 *IndexOperation) error
	VisitAlterTable(__obf_59d5298954456b06 *AlterTable) error
	VisitAlterTableAttachPartition(__obf_59d5298954456b06 *AlterTableAttachPartition) error
	VisitAlterTableDetachPartition(__obf_59d5298954456b06 *AlterTableDetachPartition) error
	VisitAlterTableDropPartition(__obf_59d5298954456b06 *AlterTableDropPartition) error
	VisitAlterTableFreezePartition(__obf_59d5298954456b06 *AlterTableFreezePartition) error
	VisitAlterTableAddColumn(__obf_59d5298954456b06 *AlterTableAddColumn) error
	VisitAlterTableAddIndex(__obf_59d5298954456b06 *AlterTableAddIndex) error
	VisitAlterTableAddProjection(__obf_59d5298954456b06 *AlterTableAddProjection) error
	VisitTableProjection(__obf_59d5298954456b06 *TableProjection) error
	VisitProjectionOrderBy(__obf_59d5298954456b06 *ProjectionOrderByClause) error
	VisitProjectionSelect(__obf_59d5298954456b06 *ProjectionSelectStmt) error
	VisitAlterTableDropColumn(__obf_59d5298954456b06 *AlterTableDropColumn) error
	VisitAlterTableDropIndex(__obf_59d5298954456b06 *AlterTableDropIndex) error
	VisitAlterTableDropProjection(__obf_59d5298954456b06 *AlterTableDropProjection) error
	VisitAlterTableRemoveTTL(__obf_59d5298954456b06 *AlterTableRemoveTTL) error
	VisitAlterTableClearColumn(__obf_59d5298954456b06 *AlterTableClearColumn) error
	VisitAlterTableClearIndex(__obf_59d5298954456b06 *AlterTableClearIndex) error
	VisitAlterTableClearProjection(__obf_59d5298954456b06 *AlterTableClearProjection) error
	VisitAlterTableMaterializeIndex(__obf_59d5298954456b06 *AlterTableMaterializeIndex) error
	VisitAlterTableMaterializeProjection(__obf_59d5298954456b06 *AlterTableMaterializeProjection) error
	VisitAlterTableRenameColumn(__obf_59d5298954456b06 *AlterTableRenameColumn) error
	VisitAlterTableModifyTTL(__obf_59d5298954456b06 *AlterTableModifyTTL) error
	VisitAlterTableModifyQuery(__obf_59d5298954456b06 *AlterTableModifyQuery) error
	VisitAlterTableModifyColumn(__obf_59d5298954456b06 *AlterTableModifyColumn) error
	VisitAlterTableReplacePartition(__obf_59d5298954456b06 *AlterTableReplacePartition) error
	VisitRemovePropertyType(__obf_59d5298954456b06 *RemovePropertyType) error
	VisitTableIndex(__obf_59d5298954456b06 *TableIndex) error
	VisitIdent(__obf_59d5298954456b06 *Ident) error
	VisitUUID(__obf_59d5298954456b06 *UUID) error
	VisitCreateDatabase(__obf_aa8130793a1a40bc *CreateDatabase) error
	VisitTableOption(__obf_53d0a43f0057ca12 *TableOption) error
	VisitTableConstraint(__obf_aa8130793a1a40bc *TableConstraint) error
	VisitCreateTable(__obf_aa8130793a1a40bc *CreateTable) error
	VisitCreateMaterializedView(__obf_59d5298954456b06 *CreateMaterializedView) error
	VisitCreateView(__obf_59d5298954456b06 *CreateView) error
	VisitCreateFunction(__obf_59d5298954456b06 *CreateFunction) error
	VisitRoleName(__obf_59d5298954456b06 *RoleName) error
	VisitSettingPair(__obf_59d5298954456b06 *SettingPair) error
	VisitRoleSetting(__obf_59d5298954456b06 *RoleSetting) error
	VisitCreateRole(__obf_59d5298954456b06 *CreateRole) error
	VisitCreateUser(__obf_59d5298954456b06 *CreateUser) error
	VisitAuthenticationClause(__obf_59d5298954456b06 *AuthenticationClause) error
	VisitHostClause(__obf_59d5298954456b06 *HostClause) error
	VisitDefaultRoleClause(__obf_59d5298954456b06 *DefaultRoleClause) error
	VisitGranteesClause(__obf_59d5298954456b06 *GranteesClause) error
	VisitAlterRole(__obf_59d5298954456b06 *AlterRole) error
	VisitRoleRenamePair(__obf_59d5298954456b06 *RoleRenamePair) error
	VisitDestinationExpr(__obf_59d5298954456b06 *DestinationClause) error
	VisitConstraintClause(__obf_59d5298954456b06 *ConstraintClause) error
	VisitConstraintExpr(__obf_59d5298954456b06 *ConstraintClause) error
	VisitNullLiteral(__obf_59d5298954456b06 *NullLiteral) error
	VisitNotNullLiteral(__obf_59d5298954456b06 *NotNullLiteral) error
	VisitNestedIdentifier(__obf_59d5298954456b06 *NestedIdentifier) error
	VisitColumnIdentifier(__obf_59d5298954456b06 *ColumnIdentifier) error
	VisitTableIdentifier(__obf_59d5298954456b06 *TableIdentifier) error
	VisitTableSchemaExpr(__obf_59d5298954456b06 *SchemaClause) error
	VisitTableArgListExpr(__obf_59d5298954456b06 *TableArgListExpr) error
	VisitTableFunctionExpr(__obf_59d5298954456b06 *TableFunctionExpr) error
	VisitOnClusterExpr(__obf_59d5298954456b06 *ClusterClause) error
	VisitPartitionExpr(__obf_59d5298954456b06 *PartitionClause) error
	VisitPartitionByExpr(__obf_59d5298954456b06 *PartitionByClause) error
	VisitPrimaryKeyExpr(__obf_59d5298954456b06 *PrimaryKeyClause) error
	VisitSampleByExpr(__obf_59d5298954456b06 *SampleByClause) error
	VisitTTLExpr(__obf_59d5298954456b06 *TTLExpr) error
	VisitTTLExprList(__obf_59d5298954456b06 *TTLClause) error
	VisitTTLPolicy(__obf_59d5298954456b06 *TTLPolicy) error
	VisitTTLPolicyRule(__obf_59d5298954456b06 *TTLPolicyRule) error
	VisitTTLPolicyItemAction(__obf_59d5298954456b06 *TTLPolicyRuleAction) error
	VisitRefreshExpr(__obf_59d5298954456b06 *RefreshExpr) error
	VisitOrderByExpr(__obf_59d5298954456b06 *OrderExpr) error
	VisitOrderByListExpr(__obf_59d5298954456b06 *OrderByClause) error
	VisitSettingsExpr(__obf_59d5298954456b06 *SettingExprList) error
	VisitSettingsExprList(__obf_59d5298954456b06 *SettingsClause) error
	VisitParamExprList(__obf_59d5298954456b06 *ParamExprList) error
	VisitMapLiteral(__obf_59d5298954456b06 *MapLiteral) error
	VisitArrayParamList(__obf_59d5298954456b06 *ArrayParamList) error
	VisitQueryParam(__obf_59d5298954456b06 *QueryParam) error
	VisitObjectParams(__obf_59d5298954456b06 *ObjectParams) error
	VisitFunctionExpr(__obf_59d5298954456b06 *FunctionExpr) error
	VisitWindowFunctionExpr(__obf_59d5298954456b06 *WindowFunctionExpr) error
	VisitColumnDef(__obf_59d5298954456b06 *ColumnDef) error
	VisitColumnExpr(__obf_59d5298954456b06 *ColumnExpr) error
	VisitTypedPlaceholder(__obf_59d5298954456b06 *TypedPlaceholder) error
	VisitScalarType(__obf_59d5298954456b06 *ScalarType) error
	VisitJSONType(__obf_59d5298954456b06 *JSONType) error
	VisitPropertyType(__obf_59d5298954456b06 *PropertyType) error
	VisitTypeWithParams(__obf_59d5298954456b06 *TypeWithParams) error
	VisitComplexType(__obf_59d5298954456b06 *ComplexType) error
	VisitNestedType(__obf_59d5298954456b06 *NestedType) error
	VisitCompressionCodec(__obf_59d5298954456b06 *CompressionCodec) error
	VisitNumberLiteral(__obf_59d5298954456b06 *NumberLiteral) error
	VisitStringLiteral(__obf_59d5298954456b06 *StringLiteral) error
	VisitRatioExpr(__obf_59d5298954456b06 *RatioExpr) error
	VisitEnumValue(__obf_59d5298954456b06 *EnumValue) error
	VisitEnumType(__obf_59d5298954456b06 *EnumType) error
	VisitIntervalExpr(__obf_59d5298954456b06 *IntervalExpr) error
	VisitEngineExpr(__obf_59d5298954456b06 *EngineExpr) error
	VisitColumnTypeExpr(__obf_59d5298954456b06 *ColumnTypeExpr) error
	VisitColumnArgList(__obf_59d5298954456b06 *ColumnArgList) error
	VisitColumnExprList(__obf_59d5298954456b06 *ColumnExprList) error
	VisitWhenExpr(__obf_59d5298954456b06 *WhenClause) error
	VisitCaseExpr(__obf_59d5298954456b06 *CaseExpr) error
	VisitCastExpr(__obf_59d5298954456b06 *CastExpr) error
	VisitWithExpr(__obf_59d5298954456b06 *WithClause) error
	VisitTopExpr(__obf_59d5298954456b06 *TopClause) error
	VisitCreateLiveView(__obf_59d5298954456b06 *CreateLiveView) error
	VisitWithTimeoutExpr(__obf_59d5298954456b06 *WithTimeoutClause) error
	VisitTableExpr(__obf_59d5298954456b06 *TableExpr) error
	VisitOnExpr(__obf_59d5298954456b06 *OnClause) error
	VisitUsingExpr(__obf_59d5298954456b06 *UsingClause) error
	VisitJoinExpr(__obf_59d5298954456b06 *JoinExpr) error
	VisitJoinConstraintExpr(__obf_59d5298954456b06 *JoinConstraintClause) error
	VisitJoinTableExpr(__obf_59d5298954456b06 *JoinTableExpr) error
	VisitFromExpr(__obf_59d5298954456b06 *FromClause) error
	VisitIsNullExpr(__obf_59d5298954456b06 *IsNullExpr) error
	VisitIsNotNullExpr(__obf_59d5298954456b06 *IsNotNullExpr) error
	VisitAliasExpr(__obf_59d5298954456b06 *AliasExpr) error
	VisitWhereExpr(__obf_59d5298954456b06 *WhereClause) error
	VisitPrewhereExpr(__obf_59d5298954456b06 *PrewhereClause) error
	VisitGroupByExpr(__obf_59d5298954456b06 *GroupByClause) error
	VisitHavingExpr(__obf_59d5298954456b06 *HavingClause) error
	VisitLimitExpr(__obf_59d5298954456b06 *LimitClause) error
	VisitLimitByExpr(__obf_59d5298954456b06 *LimitByClause) error
	VisitWindowConditionExpr(__obf_59d5298954456b06 *WindowExpr) error
	VisitWindowExpr(__obf_59d5298954456b06 *WindowClause) error
	VisitWindowFrameExpr(__obf_59d5298954456b06 *WindowFrameClause) error
	VisitWindowFrameExtendExpr(__obf_59d5298954456b06 *WindowFrameExtendExpr) error
	VisitBetweenClause(__obf_59d5298954456b06 *BetweenClause) error
	VisitWindowFrameCurrentRow(__obf_59d5298954456b06 *WindowFrameCurrentRow) error
	VisitWindowFrameUnbounded(__obf_59d5298954456b06 *WindowFrameUnbounded) error
	VisitWindowFrameNumber(__obf_59d5298954456b06 *WindowFrameNumber) error
	VisitArrayJoinExpr(__obf_59d5298954456b06 *ArrayJoinClause) error
	VisitSelectQuery(__obf_59d5298954456b06 *SelectQuery) error
	VisitSubQueryExpr(__obf_59d5298954456b06 *SubQuery) error
	VisitNotExpr(__obf_59d5298954456b06 *NotExpr) error
	VisitNegateExpr(__obf_59d5298954456b06 *NegateExpr) error
	VisitGlobalInExpr(__obf_59d5298954456b06 *GlobalInOperation) error
	VisitExtractExpr(__obf_59d5298954456b06 *ExtractExpr) error
	VisitDropDatabase(__obf_59d5298954456b06 *DropDatabase) error
	VisitDropStmt(__obf_59d5298954456b06 *DropStmt) error
	VisitDropUserOrRole(__obf_59d5298954456b06 *DropUserOrRole) error
	VisitUseExpr(__obf_59d5298954456b06 *UseStmt) error
	VisitSetExpr(__obf_59d5298954456b06 *SetStmt) error
	VisitFormatExpr(__obf_59d5298954456b06 *FormatClause) error
	VisitOptimizeExpr(__obf_59d5298954456b06 *OptimizeStmt) error
	VisitDeduplicateExpr(__obf_59d5298954456b06 *DeduplicateClause) error
	VisitSystemExpr(__obf_59d5298954456b06 *SystemStmt) error
	VisitSystemFlushExpr(__obf_59d5298954456b06 *SystemFlushExpr) error
	VisitSystemReloadExpr(__obf_59d5298954456b06 *SystemReloadExpr) error
	VisitSystemSyncExpr(__obf_59d5298954456b06 *SystemSyncExpr) error
	VisitSystemCtrlExpr(__obf_59d5298954456b06 *SystemCtrlExpr) error
	VisitSystemDropExpr(__obf_59d5298954456b06 *SystemDropExpr) error
	VisitTruncateTable(__obf_59d5298954456b06 *TruncateTable) error
	VisitSampleRatioExpr(__obf_59d5298954456b06 *SampleClause) error
	VisitPlaceHolderExpr(__obf_59d5298954456b06 *PlaceHolder) error
	VisitDeleteFromExpr(__obf_59d5298954456b06 *DeleteClause) error
	VisitColumnNamesExpr(__obf_59d5298954456b06 *ColumnNamesExpr) error
	VisitValuesExpr(__obf_59d5298954456b06 *AssignmentValues) error
	VisitInsertExpr(__obf_59d5298954456b06 *InsertStmt) error
	VisitCheckExpr(__obf_59d5298954456b06 *CheckStmt) error
	VisitUnaryExpr(__obf_59d5298954456b06 *UnaryExpr) error
	VisitRenameStmt(__obf_59d5298954456b06 *RenameStmt) error
	VisitExplainExpr(__obf_59d5298954456b06 *ExplainStmt) error
	VisitPrivilegeExpr(__obf_59d5298954456b06 *PrivilegeClause) error
	VisitGrantPrivilegeExpr(__obf_59d5298954456b06 *GrantPrivilegeStmt) error
	VisitSelectItem(__obf_59d5298954456b06 *SelectItem) error
	VisitKey(__obf_9b3d41a74ade1743 *Key) error

	Enter(__obf_59d5298954456b06 Expr)
	Leave(__obf_59d5298954456b06 Expr)
}

type VisitFunc func(__obf_59d5298954456b06 Expr) error

type DefaultASTVisitor struct {
	Visit VisitFunc
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitOperationExpr(__obf_59d5298954456b06 *OperationExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTernaryExpr(__obf_59d5298954456b06 *TernaryOperation) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitBinaryExpr(__obf_59d5298954456b06 *BinaryOperation) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitIndexOperation(__obf_59d5298954456b06 *IndexOperation) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitJoinTableExpr(__obf_59d5298954456b06 *JoinTableExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTable(__obf_59d5298954456b06 *AlterTable) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableAttachPartition(__obf_59d5298954456b06 *AlterTableAttachPartition) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableDetachPartition(__obf_59d5298954456b06 *AlterTableDetachPartition) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableDropPartition(__obf_59d5298954456b06 *AlterTableDropPartition) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableFreezePartition(__obf_59d5298954456b06 *AlterTableFreezePartition) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableAddColumn(__obf_59d5298954456b06 *AlterTableAddColumn) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableAddIndex(__obf_59d5298954456b06 *AlterTableAddIndex) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableAddProjection(__obf_59d5298954456b06 *AlterTableAddProjection) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitProjectionOrderBy(__obf_59d5298954456b06 *ProjectionOrderByClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitProjectionSelect(__obf_59d5298954456b06 *ProjectionSelectStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableProjection(__obf_59d5298954456b06 *TableProjection) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableDropColumn(__obf_59d5298954456b06 *AlterTableDropColumn) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableDropIndex(__obf_59d5298954456b06 *AlterTableDropIndex) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableDropProjection(__obf_59d5298954456b06 *AlterTableDropProjection) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableRemoveTTL(__obf_59d5298954456b06 *AlterTableRemoveTTL) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableClearColumn(__obf_59d5298954456b06 *AlterTableClearColumn) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableClearIndex(__obf_59d5298954456b06 *AlterTableClearIndex) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableClearProjection(__obf_59d5298954456b06 *AlterTableClearProjection) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableMaterializeProjection(__obf_59d5298954456b06 *AlterTableMaterializeProjection) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableMaterializeIndex(__obf_59d5298954456b06 *AlterTableMaterializeIndex) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableRenameColumn(__obf_59d5298954456b06 *AlterTableRenameColumn) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableModifyQuery(__obf_59d5298954456b06 *AlterTableModifyQuery) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableModifyTTL(__obf_59d5298954456b06 *AlterTableModifyTTL) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableModifyColumn(__obf_59d5298954456b06 *AlterTableModifyColumn) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterTableReplacePartition(__obf_59d5298954456b06 *AlterTableReplacePartition) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRemovePropertyType(__obf_59d5298954456b06 *RemovePropertyType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableOption(__obf_53d0a43f0057ca12 *TableOption) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_53d0a43f0057ca12)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableIndex(__obf_59d5298954456b06 *TableIndex) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitKey(__obf_9b3d41a74ade1743 *Key) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_9b3d41a74ade1743)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitIdent(__obf_59d5298954456b06 *Ident) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitUUID(__obf_59d5298954456b06 *UUID) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateDatabase(__obf_59d5298954456b06 *CreateDatabase) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateTable(__obf_59d5298954456b06 *CreateTable) error {
	return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableConstraint(__obf_59d5298954456b06 *TableConstraint) error {
	return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateMaterializedView(__obf_59d5298954456b06 *CreateMaterializedView) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateView(__obf_59d5298954456b06 *CreateView) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateFunction(__obf_59d5298954456b06 *CreateFunction) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRoleName(__obf_59d5298954456b06 *RoleName) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSettingPair(__obf_59d5298954456b06 *SettingPair) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRoleSetting(__obf_59d5298954456b06 *RoleSetting) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateRole(__obf_59d5298954456b06 *CreateRole) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateUser(__obf_59d5298954456b06 *CreateUser) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAuthenticationClause(__obf_59d5298954456b06 *AuthenticationClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitHostClause(__obf_59d5298954456b06 *HostClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDefaultRoleClause(__obf_59d5298954456b06 *DefaultRoleClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitGranteesClause(__obf_59d5298954456b06 *GranteesClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAlterRole(__obf_59d5298954456b06 *AlterRole) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRoleRenamePair(__obf_59d5298954456b06 *RoleRenamePair) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDestinationExpr(__obf_59d5298954456b06 *DestinationClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitConstraintClause(__obf_59d5298954456b06 *ConstraintClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitConstraintExpr(__obf_59d5298954456b06 *ConstraintClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNullLiteral(__obf_59d5298954456b06 *NullLiteral) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNotNullLiteral(__obf_59d5298954456b06 *NotNullLiteral) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNestedIdentifier(__obf_59d5298954456b06 *NestedIdentifier) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnIdentifier(__obf_59d5298954456b06 *ColumnIdentifier) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableIdentifier(__obf_59d5298954456b06 *TableIdentifier) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableSchemaExpr(__obf_59d5298954456b06 *SchemaClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableArgListExpr(__obf_59d5298954456b06 *TableArgListExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableFunctionExpr(__obf_59d5298954456b06 *TableFunctionExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitOnClusterExpr(__obf_59d5298954456b06 *ClusterClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPartitionExpr(__obf_59d5298954456b06 *PartitionClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPartitionByExpr(__obf_59d5298954456b06 *PartitionByClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPrimaryKeyExpr(__obf_59d5298954456b06 *PrimaryKeyClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSampleByExpr(__obf_59d5298954456b06 *SampleByClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTTLExpr(__obf_59d5298954456b06 *TTLExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTTLExprList(__obf_59d5298954456b06 *TTLClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTTLPolicy(__obf_59d5298954456b06 *TTLPolicy) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTTLPolicyRule(__obf_59d5298954456b06 *TTLPolicyRule) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTTLPolicyItemAction(__obf_59d5298954456b06 *TTLPolicyRuleAction) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRefreshExpr(__obf_59d5298954456b06 *RefreshExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitOrderByExpr(__obf_59d5298954456b06 *OrderExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitOrderByListExpr(__obf_59d5298954456b06 *OrderByClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSettingsExpr(__obf_59d5298954456b06 *SettingExprList) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSettingsExprList(__obf_59d5298954456b06 *SettingsClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitParamExprList(__obf_59d5298954456b06 *ParamExprList) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitArrayParamList(__obf_59d5298954456b06 *ArrayParamList) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitQueryParam(__obf_59d5298954456b06 *QueryParam) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitMapLiteral(__obf_59d5298954456b06 *MapLiteral) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitObjectParams(__obf_59d5298954456b06 *ObjectParams) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitFunctionExpr(__obf_59d5298954456b06 *FunctionExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowFunctionExpr(__obf_59d5298954456b06 *WindowFunctionExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnDef(__obf_59d5298954456b06 *ColumnDef) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnExpr(__obf_59d5298954456b06 *ColumnExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTypedPlaceholder(__obf_59d5298954456b06 *TypedPlaceholder) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitScalarType(__obf_59d5298954456b06 *ScalarType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitJSONType(__obf_59d5298954456b06 *JSONType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPropertyType(__obf_59d5298954456b06 *PropertyType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTypeWithParams(__obf_59d5298954456b06 *TypeWithParams) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitComplexType(__obf_59d5298954456b06 *ComplexType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNestedType(__obf_59d5298954456b06 *NestedType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCompressionCodec(__obf_59d5298954456b06 *CompressionCodec) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNumberLiteral(__obf_59d5298954456b06 *NumberLiteral) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitStringLiteral(__obf_59d5298954456b06 *StringLiteral) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRatioExpr(__obf_59d5298954456b06 *RatioExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitEnumValue(__obf_59d5298954456b06 *EnumValue) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitEnumType(__obf_59d5298954456b06 *EnumType) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitIntervalExpr(__obf_59d5298954456b06 *IntervalExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitEngineExpr(__obf_59d5298954456b06 *EngineExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnTypeExpr(__obf_59d5298954456b06 *ColumnTypeExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnArgList(__obf_59d5298954456b06 *ColumnArgList) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnExprList(__obf_59d5298954456b06 *ColumnExprList) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWhenExpr(__obf_59d5298954456b06 *WhenClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCaseExpr(__obf_59d5298954456b06 *CaseExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCastExpr(__obf_59d5298954456b06 *CastExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWithExpr(__obf_59d5298954456b06 *WithClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTopExpr(__obf_59d5298954456b06 *TopClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCreateLiveView(__obf_59d5298954456b06 *CreateLiveView) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWithTimeoutExpr(__obf_59d5298954456b06 *WithTimeoutClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTableExpr(__obf_59d5298954456b06 *TableExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitOnExpr(__obf_59d5298954456b06 *OnClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitUsingExpr(__obf_59d5298954456b06 *UsingClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitJoinExpr(__obf_59d5298954456b06 *JoinExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitJoinConstraintExpr(__obf_59d5298954456b06 *JoinConstraintClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitFromExpr(__obf_59d5298954456b06 *FromClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitIsNullExpr(__obf_59d5298954456b06 *IsNullExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitIsNotNullExpr(__obf_59d5298954456b06 *IsNotNullExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitAliasExpr(__obf_59d5298954456b06 *AliasExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWhereExpr(__obf_59d5298954456b06 *WhereClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPrewhereExpr(__obf_59d5298954456b06 *PrewhereClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitGroupByExpr(__obf_59d5298954456b06 *GroupByClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitHavingExpr(__obf_59d5298954456b06 *HavingClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitLimitExpr(__obf_59d5298954456b06 *LimitClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitLimitByExpr(__obf_59d5298954456b06 *LimitByClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowConditionExpr(__obf_59d5298954456b06 *WindowExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowExpr(__obf_59d5298954456b06 *WindowClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowFrameExpr(__obf_59d5298954456b06 *WindowFrameClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowFrameExtendExpr(__obf_59d5298954456b06 *WindowFrameExtendExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitBetweenClause(__obf_59d5298954456b06 *BetweenClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowFrameCurrentRow(__obf_59d5298954456b06 *WindowFrameCurrentRow) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowFrameUnbounded(__obf_59d5298954456b06 *WindowFrameUnbounded) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitWindowFrameNumber(__obf_59d5298954456b06 *WindowFrameNumber) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitArrayJoinExpr(__obf_59d5298954456b06 *ArrayJoinClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSelectQuery(__obf_59d5298954456b06 *SelectQuery) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSubQueryExpr(__obf_59d5298954456b06 *SubQuery) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNotExpr(__obf_59d5298954456b06 *NotExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitNegateExpr(__obf_59d5298954456b06 *NegateExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitGlobalInExpr(__obf_59d5298954456b06 *GlobalInOperation) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitExtractExpr(__obf_59d5298954456b06 *ExtractExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDropDatabase(__obf_59d5298954456b06 *DropDatabase) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDropStmt(__obf_59d5298954456b06 *DropStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDropUserOrRole(__obf_59d5298954456b06 *DropUserOrRole) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitUseExpr(__obf_59d5298954456b06 *UseStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCTEExpr(__obf_59d5298954456b06 *CTEStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSetExpr(__obf_59d5298954456b06 *SetStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitFormatExpr(__obf_59d5298954456b06 *FormatClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitOptimizeExpr(__obf_59d5298954456b06 *OptimizeStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDeduplicateExpr(__obf_59d5298954456b06 *DeduplicateClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSystemExpr(__obf_59d5298954456b06 *SystemStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSystemFlushExpr(__obf_59d5298954456b06 *SystemFlushExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSystemReloadExpr(__obf_59d5298954456b06 *SystemReloadExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSystemSyncExpr(__obf_59d5298954456b06 *SystemSyncExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSystemCtrlExpr(__obf_59d5298954456b06 *SystemCtrlExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSystemDropExpr(__obf_59d5298954456b06 *SystemDropExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitTruncateTable(__obf_59d5298954456b06 *TruncateTable) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSampleRatioExpr(__obf_59d5298954456b06 *SampleClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPlaceHolderExpr(__obf_59d5298954456b06 *PlaceHolder) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitDeleteFromExpr(__obf_59d5298954456b06 *DeleteClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitColumnNamesExpr(__obf_59d5298954456b06 *ColumnNamesExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitValuesExpr(__obf_59d5298954456b06 *AssignmentValues) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitInsertExpr(__obf_59d5298954456b06 *InsertStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitCheckExpr(__obf_59d5298954456b06 *CheckStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitUnaryExpr(__obf_59d5298954456b06 *UnaryExpr) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitRenameStmt(__obf_59d5298954456b06 *RenameStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitExplainExpr(__obf_59d5298954456b06 *ExplainStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitPrivilegeExpr(__obf_59d5298954456b06 *PrivilegeClause) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitGrantPrivilegeExpr(__obf_59d5298954456b06 *GrantPrivilegeStmt) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) VisitSelectItem(__obf_59d5298954456b06 *SelectItem) error {
	if __obf_fb0bdfb74e31212e.Visit != nil {
		return __obf_fb0bdfb74e31212e.Visit(__obf_59d5298954456b06)
	}
	return nil
}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) Enter(__obf_59d5298954456b06 Expr) {}

func (__obf_fb0bdfb74e31212e *DefaultASTVisitor) Leave(__obf_59d5298954456b06 Expr) {}
