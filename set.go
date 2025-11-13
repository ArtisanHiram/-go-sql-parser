package __obf_5c48c36c492a1059

type Set[T comparable] struct {
	__obf_262e7b6fc564b6bc map[T]struct{}
}

func NewSet[T comparable](__obf_bc003afb32d9cd40 ...T) *Set[T] {
	__obf_262e7b6fc564b6bc := make(map[T]struct{})
	for _, __obf_e06acffc305230ab := range __obf_bc003afb32d9cd40 {
		__obf_262e7b6fc564b6bc[__obf_e06acffc305230ab] = struct{}{}
	}
	return &Set[T]{__obf_262e7b6fc564b6bc: __obf_262e7b6fc564b6bc}
}

func (__obf_0c5b8095bb1bcae5 *Set[T]) Add(__obf_e06acffc305230ab T) {
	__obf_0c5b8095bb1bcae5.__obf_262e7b6fc564b6bc[__obf_e06acffc305230ab] = struct{}{}
}

func (__obf_0c5b8095bb1bcae5 *Set[T]) Remove(__obf_e06acffc305230ab T) {
	delete(__obf_0c5b8095bb1bcae5.__obf_262e7b6fc564b6bc, __obf_e06acffc305230ab)
}

func (__obf_0c5b8095bb1bcae5 *Set[T]) Contains(__obf_e06acffc305230ab T) bool {
	_, __obf_67c6590942e60f75 := __obf_0c5b8095bb1bcae5.__obf_262e7b6fc564b6bc[__obf_e06acffc305230ab]
	return __obf_67c6590942e60f75
}

func (__obf_0c5b8095bb1bcae5 *Set[T]) Members() []T {
	__obf_bc003afb32d9cd40 := make([]T, 0, len(__obf_0c5b8095bb1bcae5.__obf_262e7b6fc564b6bc))
	for __obf_e06acffc305230ab := range __obf_0c5b8095bb1bcae5.__obf_262e7b6fc564b6bc {
		__obf_bc003afb32d9cd40 = append(__obf_bc003afb32d9cd40, __obf_e06acffc305230ab)
	}
	return __obf_bc003afb32d9cd40
}
