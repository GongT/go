// @exported
package collection

// Fill 填充切片
func Fill[E any](s []E, value E) {
	for i := range s {
		s[i] = value
	}
}
