package __obf_5c48c36c492a1059

func (__obf_6c08726dd835665f *Parser) __obf_f38dc18a296c59fe(__obf_ec144168e09b07ef Pos) (*DropDatabase, error) {
	if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDatabase); __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_a49c37e58132bcbe, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_5625dca650d2f057()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_72000b815a469a34 := __obf_90fcaf5938886ced.End()

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}
	if __obf_5534fedf4db802f7 != nil {
		__obf_72000b815a469a34 = __obf_5534fedf4db802f7.End()
	}

	return &DropDatabase{
		DropPos:      __obf_ec144168e09b07ef,
		Name:         __obf_90fcaf5938886ced,
		IfExists:     __obf_a49c37e58132bcbe,
		OnCluster:    __obf_5534fedf4db802f7,
		StatementEnd: __obf_72000b815a469a34,
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_ecfc302f04260e15(__obf_ec144168e09b07ef Pos) (*DropStmt, error) {
	var __obf_9edfdbf217bdc22c bool
	__obf_954f8dd2d5eec073 := KeywordTable
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordDictionary):
		__obf_954f8dd2d5eec073 = KeywordDictionary
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordView):
		__obf_954f8dd2d5eec073 = KeywordView
	default:
		__obf_9edfdbf217bdc22c = __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordTemporary)
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordTable); __obf_f9df8023208e8f14 != nil {
			return nil, __obf_f9df8023208e8f14
		}
	}

	__obf_a49c37e58132bcbe, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_4c8ef15bbd069810()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_90fcaf5938886ced, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_0c6a24c0531f90e9(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_5534fedf4db802f7, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_da3e5916d55d9c7b(__obf_6c08726dd835665f.Start())
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	__obf_6b5b9116b4bb5d66, __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_679f1bcc0084c5d8()
	if __obf_f9df8023208e8f14 != nil {
		return nil, __obf_f9df8023208e8f14
	}

	return &DropStmt{
		DropPos:      __obf_ec144168e09b07ef,
		DropTarget:   __obf_954f8dd2d5eec073,
		Name:         __obf_90fcaf5938886ced,
		IfExists:     __obf_a49c37e58132bcbe,
		OnCluster:    __obf_5534fedf4db802f7,
		IsTemporary:  __obf_9edfdbf217bdc22c,
		Modifier:     __obf_6b5b9116b4bb5d66,
		StatementEnd: __obf_6c08726dd835665f.Start(),
	}, nil
}

func (__obf_6c08726dd835665f *Parser) __obf_679f1bcc0084c5d8() (string, error) {
	switch {
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordSync):
		return "SYNC", nil
	case __obf_6c08726dd835665f.__obf_3fe43dc28adce3b4(KeywordNo):
		if __obf_f9df8023208e8f14 := __obf_6c08726dd835665f.__obf_dacc31b9f04ce5fe(KeywordDelay); __obf_f9df8023208e8f14 != nil {
			return "", __obf_f9df8023208e8f14
		}
		return "NO DELAY", nil
	}
	return "", nil
}
