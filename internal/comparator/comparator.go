package comparator

import (
	"fmt"
	"math"
	"sort"
	"strings"

	dsldsl "review-caliber-discrepancy-signoff/internal/dsl"
	"review-caliber-discrepancy-signoff/pkg/types"
)

// MatchFieldToCaliber calculates the mapping between a SQL field and caliber semantic tags
func MatchFieldToCaliber(sqlField *types.SQLField, caliberAST *dsldsl.CaliberAST) (*types.FieldMapping, error) {
	if sqlField == nil {
		return nil, fmt.Errorf("sql field is nil")
	}
	if caliberAST == nil {
		// No caliber AST means no mapping possible
		return types.NewFieldMapping(sqlField, nil, 0.0, types.StatusRejected), nil
	}

	// Extract semantic tags from caliber AST
	semanticTags := dsldsl.ExtractSemanticTags(caliberAST)

	bestScore := 0.0
	var bestTag string
	var bestMatchedValue string

	fieldName := strings.ToLower(sqlField.Name)
	if sqlField.Alias != "" {
		fieldName = strings.ToLower(sqlField.Alias)
	}

	// Find best matching semantic tag
	for tag, values := range semanticTags {
		for _, value := range values {
			score := CalculateMatchScore(fieldName, tag, value)
			if score > bestScore {
				bestScore = score
				bestTag = tag
				bestMatchedValue = value
			}
		}
	}

	// Determine status based on score
	status := AssignStatus(bestScore)

	// Note: types.FieldMapping expects *types.CaliberAST, but we work with *dsldsl.CaliberAST
	// We set CaliberNode to nil since the match info is captured in MatchScore and Status
	// The matched semantic info is still available through bestTag and bestMatchedValue
	mapping := types.NewFieldMapping(sqlField, nil, bestScore, status)
	_ = bestTag       // Semantic tag of the match
	_ = bestMatchedValue // Value that was matched
	return mapping, nil
}

// CalculateMatchScore calculates similarity between field name and semantic tag/value
// Score range: 0.0 to 1.0
func CalculateMatchScore(fieldName, semanticTag, tagValue string) float64 {
	fieldName = strings.ToLower(fieldName)
	semanticTag = strings.ToLower(semanticTag)
	tagValue = strings.ToLower(tagValue)

	// Exact match with semantic tag
	if fieldName == semanticTag && semanticTag != "" {
		return 1.0
	}

	// Exact match with tag value (only if tagValue is meaningful)
	if tagValue != "" && fieldName == tagValue {
		return 0.95
	}

	// Field name contains semantic tag (only if semanticTag is meaningful)
	if semanticTag != "" && (strings.Contains(fieldName, semanticTag) || strings.Contains(semanticTag, fieldName)) {
		return 0.8
	}

	// Field name contains tag value (only if tagValue is meaningful)
	if tagValue != "" && (strings.Contains(fieldName, tagValue) || strings.Contains(tagValue, fieldName)) {
		return 0.75
	}

	// Calculate Levenshtein distance-based similarity for remaining cases
	tagScore := 0.0
	valueScore := 0.0

	if semanticTag != "" {
		tagScore = similarityScore(fieldName, semanticTag)
	}
	if tagValue != "" {
		valueScore = similarityScore(fieldName, tagValue)
	}

	// Return the better of the two scores
	bestScore := math.Max(tagScore, valueScore)

	// If both are empty, return 0
	if bestScore == 0 && semanticTag == "" && tagValue == "" {
		return 0.0
	}

	// Apply a penalty for very different lengths (only if we have something to compare)
	if semanticTag != "" && len(semanticTag) > 0 {
		avgLen := (len(fieldName) + len(semanticTag)) / 2
		if avgLen > 0 {
			lengthDiff := math.Abs(float64(len(fieldName) - len(semanticTag))) / float64(avgLen)
			bestScore *= (1.0 - lengthDiff*0.3) // Up to 30% penalty for length mismatch
		}
	}

	// Cap at reasonable minimum
	if bestScore < 0.1 {
		bestScore = 0.1
	}

	return bestScore
}

// similarityScore calculates normalized similarity between two strings
func similarityScore(s1, s2 string) float64 {
	if s1 == s2 {
		return 1.0
	}
	if len(s1) == 0 || len(s2) == 0 {
		return 0.0
	}

	// Calculate Levenshtein distance
	distance := levenshteinDistance(s1, s2)
	maxLen := math.Max(float64(len(s1)), float64(len(s2)))

	return 1.0 - float64(distance)/maxLen
}

// levenshteinDistance calculates the Levenshtein edit distance between two strings
func levenshteinDistance(s1, s2 string) int {
	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}

	// Create matrix
	matrix := make([][]int, len(s1)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(s2)+1)
	}

	// Initialize first row and column
	for i := 0; i <= len(s1); i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= len(s2); j++ {
		matrix[0][j] = j
	}

	// Fill in the rest of the matrix
	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ {
			cost := 0
			if s1[i-1] != s2[j-1] {
				cost = 1
			}
			matrix[i][j] = min(
				matrix[i-1][j]+1,      // deletion
				matrix[i][j-1]+1,       // insertion
				matrix[i-1][j-1]+cost,  // substitution
			)
		}
	}

	return matrix[len(s1)][len(s2)]
}

// DetectDiscrepancies detects all field-level discrepancies between SQL fields and caliber AST
func DetectDiscrepancies(sqlFields []*types.SQLField, caliberAST *dsldsl.CaliberAST) []*types.DiscrepancyEntry {
	if sqlFields == nil {
		sqlFields = []*types.SQLField{}
	}

	var discrepancies []*types.DiscrepancyEntry
	caliberAST = ensureCaliberAST(caliberAST)

	// Extract semantic tags for expected caliber
	var expectedFields []string
	if caliberAST != nil {
		semanticTags := dsldsl.ExtractSemanticTags(caliberAST)
		for _, values := range semanticTags {
			expectedFields = append(expectedFields, values...)
		}
	}

	// Track which caliber fields have been matched
	matchedCaliberFields := make(map[string]bool)

	// Check each SQL field
	for _, field := range sqlFields {
		mapping, err := MatchFieldToCaliber(field, caliberAST)
		if err != nil {
			// If matching fails, treat as discrepancy
			entry := types.NewDiscrepancyEntry(
				field,
				"<无法解析>",
				"<匹配失败>",
				fmt.Sprintf("字段 %s 无法匹配到任何口径定义", field.Name),
				types.DiscrepancyRejected,
			)
			discrepancies = append(discrepancies, entry)
			continue
		}

		// Find expected caliber for this field based on semantic tag
		expectedCaliber := findExpectedCaliber(field, caliberAST)
		actualCaliber := field.Name
		if field.Alias != "" {
			actualCaliber = fmt.Sprintf("%s AS %s", field.Name, field.Alias)
		}

		// Determine discrepancy description
		var desc string
		var status types.DiscrepancyStatus

		switch mapping.Status {
		case types.StatusAgreed:
			desc = fmt.Sprintf("字段 %s 与口径 %s 匹配一致", field.Name, expectedCaliber)
			status = types.DiscrepancyAgreed
			matchedCaliberFields[expectedCaliber] = true
		case types.StatusPending:
			desc = fmt.Sprintf("字段 %s 与口径 %s 存在语义差异（匹配度 %.0f%%），需人工确认", field.Name, expectedCaliber, mapping.MatchScore*100)
			status = types.DiscrepancyPending
		case types.StatusRejected:
			desc = fmt.Sprintf("字段 %s 无法匹配到口径定义 %s，语义完全不匹配", field.Name, expectedCaliber)
			status = types.DiscrepancyRejected
		}

		entry := types.NewDiscrepancyEntry(
			field,
			expectedCaliber,
			actualCaliber,
			desc,
			status,
		)
		discrepancies = append(discrepancies, entry)
	}

	// Check for unmatched caliber definitions (present in AST but not in SQL)
	if caliberAST != nil {
		semanticTags := dsldsl.ExtractSemanticTags(caliberAST)
		for tag, values := range semanticTags {
			for _, value := range values {
				if !matchedCaliberFields[value] && value != "" {
					// This caliber definition was not matched by any SQL field
					desc := fmt.Sprintf("口径定义 %s (标签: %s) 在 SQL 中未找到对应字段", value, tag)
					// Only add as discrepancy if there are SQL fields (to avoid empty report issues)
					if len(sqlFields) > 0 {
						unmatchedEntry := &types.DiscrepancyEntry{
							SQLField:        nil,
							ExpectedCaliber: value,
							ActualCaliber:   "<SQL中未找到>",
							Description:     desc,
							Status:          types.DiscrepancyPending,
							Suggestion:      fmt.Sprintf("请确认口径 %s 是否已在 SQL 取数字段中体现", value),
						}
						discrepancies = append(discrepancies, unmatchedEntry)
					}
				}
			}
		}
	}

	return discrepancies
}

// findExpectedCaliber finds the expected caliber for a given SQL field based on semantic tags
func findExpectedCaliber(field *types.SQLField, caliberAST *dsldsl.CaliberAST) string {
	if field == nil || caliberAST == nil {
		return "<未定义>"
	}

	fieldName := strings.ToLower(field.Name)
	if field.Alias != "" {
		fieldName = strings.ToLower(field.Alias)
	}

	semanticTags := dsldsl.ExtractSemanticTags(caliberAST)

	bestMatch := ""
	bestScore := 0.0

	for tag, values := range semanticTags {
		for _, value := range values {
			score := CalculateMatchScore(fieldName, tag, value)
			if score > bestScore {
				bestScore = score
				bestMatch = value
			}
		}
	}

	if bestMatch == "" {
		return "<无对应口径>"
	}
	return bestMatch
}

// AssignStatus assigns a signoff status based on match score
// ≥0.8: 协商一致 (Agreed)
// 0.5-0.8: 待确认 (Pending)
// <0.5: 已驳回 (Rejected)
func AssignStatus(matchScore float64) types.MappingStatus {
	switch {
	case matchScore >= 0.8:
		return types.StatusAgreed
	case matchScore >= 0.5:
		return types.StatusPending
	default:
		return types.StatusRejected
	}
}

// BuildComparisonReport constructs a complete comparison report
func BuildComparisonReport(deptCode, diseaseCode string, discrepancies []*types.DiscrepancyEntry) *types.ComparisonReport {
	// Calculate summary
	stats := types.NewDiscrepancyStats(discrepancies)

	var summary strings.Builder
	summary.WriteString(fmt.Sprintf("比对完成，共检测到 %d 个字段差异。", stats.Total))

	if stats.Total > 0 {
		summary.WriteString(fmt.Sprintf(" 其中协商一致 %d 个（%.1f%%），待确认 %d 个，已驳回 %d 个。",
			stats.Agreed, stats.AgreedRate, stats.Pending, stats.Rejected))
	}

	report := types.NewComparisonReport(deptCode, diseaseCode, discrepancies, summary.String())

	return report
}

// ensureCaliberAST ensures we have a valid CaliberAST (returns nil if input is nil)
func ensureCaliberAST(ast *dsldsl.CaliberAST) *dsldsl.CaliberAST {
	return ast
}

// SortDiscrepancies sorts discrepancy entries by status and field name
func SortDiscrepancies(entries []*types.DiscrepancyEntry) {
	sort.Slice(entries, func(i, j int) bool {
		// Sort by status priority: Rejected > Pending > Agreed
		priority := func(s types.DiscrepancyStatus) int {
			switch s {
			case types.DiscrepancyRejected:
				return 0
			case types.DiscrepancyPending:
				return 1
			default:
				return 2
			}
		}

		p1 := priority(entries[i].Status)
		p2 := priority(entries[j].Status)

		if p1 != p2 {
			return p1 < p2
		}

		// Within same priority, sort by field name
		name1 := ""
		name2 := ""
		if entries[i].SQLField != nil {
			name1 = entries[i].SQLField.Name
		}
		if entries[j].SQLField != nil {
			name2 = entries[j].SQLField.Name
		}
		return name1 < name2
	})
}
