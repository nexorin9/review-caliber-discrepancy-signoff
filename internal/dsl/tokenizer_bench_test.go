package dsl

import (
	"strings"
	"testing"
)

func BenchmarkNewTokenizer(b *testing.B) {
	text := "入径率分母为编制床位 分子为实际入径人数 时间范围为2024年"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewTokenizer(text)
	}
}

func BenchmarkTokenizer_Tokens(b *testing.B) {
	text := "入径率分母为编制床位 分子为实际入径人数 时间范围为2024年 统计口径为百分比"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tokenizer := NewTokenizer(text)
		_, _ = tokenizer.Tokens()
	}
}

func BenchmarkTokenizer_LargeText(b *testing.B) {
	// Generate ~10KB caliber definition text
	var sb strings.Builder
	for i := 0; i < 100; i++ {
		sb.WriteString("入径率分母为编制床位")
		sb.WriteString("分子为实际入径人数")
		sb.WriteString("统计口径为百分比")
		sb.WriteString("计算方式为年度汇总")
	}
	text := sb.String()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tokenizer := NewTokenizer(text)
		_, _ = tokenizer.Tokens()
	}
}

func BenchmarkParseCaliberAST(b *testing.B) {
	text := "入径率分母为编制床位 分子为实际入径人数"
	tokenizer := NewTokenizer(text)
	tokens, _ := tokenizer.Tokens()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseCaliberAST(tokens)
	}
}