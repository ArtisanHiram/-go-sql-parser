package __obf_5c48c36c492a1059

func IsDigit(__obf_aa8130793a1a40bc byte) bool {
	return '0' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= '9'
}

func IsHexDigit(__obf_aa8130793a1a40bc byte) bool {
	return '0' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= '9' || 'a' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= 'f' || 'A' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= 'F'
}

func IsIdentStart(__obf_aa8130793a1a40bc byte) bool {
	return 'a' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= 'z' || 'A' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= 'Z' || __obf_aa8130793a1a40bc == '_'
}

func IsIdentPart(__obf_aa8130793a1a40bc byte) bool {
	return '0' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= '9' || 'a' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= 'z' || 'A' <= __obf_aa8130793a1a40bc && __obf_aa8130793a1a40bc <= 'Z' || __obf_aa8130793a1a40bc == '_' || __obf_aa8130793a1a40bc == '$'
}
