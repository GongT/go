package main

type listFilter struct {
	prefix string
}

func ListFilter(moduleName string) *listFilter {
	return &listFilter{prefix: moduleName}
}

func (f *listFilter) Match(importPath string) bool {
	return len(importPath) > len(f.prefix) && importPath[:len(f.prefix)] == f.prefix && importPath[len(f.prefix)] == '/'
}

func (f *listFilter) NotMatch(importPath string) bool {
	return !f.Match(importPath)
}

func (f *listFilter) Filter(input []string) []string {
	var result []string
	for _, importPath := range input {
		if f.Match(importPath) {
			result = append(result, importPath)
		}
	}
	return result
}
