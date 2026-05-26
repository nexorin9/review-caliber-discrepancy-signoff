package comparator

import (
	"testing"

	dsldsl "review-caliber-discrepancy-signoff/internal/dsl"
	"review-caliber-discrepancy-signoff/pkg/types"
)

func TestCalculateMatchScore(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		semanticTag string
		tagValue  string
		wantMin   float64 // minimum expected score
		wantMax   float64 // maximum expected score
	}{
		{
			name:       "exact match with semantic tag",
			fieldName:  "actual_beds",
			semanticTag: "beds",
			tagValue:   "actual_beds",
			wantMin:    0.9,
			wantMax:    1.0,
		},
		{
			name:       "exact match with tag value",
			fieldName:  "beds",
			semanticTag: "unit",
			tagValue:   "beds",
			wantMin:    0.9,
			wantMax:    1.0,
		},
		{
			name:       "partial match containing tag",
			fieldName:  "planned_beds",
			semanticTag: "beds",
			tagValue:   "",
			wantMin:    0.7,
			wantMax:    0.9,
		},
		{
			name:       "similar field names",
			fieldName:  "actual_beds",
			semanticTag: "beds",
			tagValue:   "planned_beds",
			wantMin:    0.5,
			wantMax:    0.9,
		},
		{
			name:       "no match - completely different",
			fieldName:  "patient_name",
			semanticTag: "beds",
			tagValue:   "beds",
			wantMin:    0.0,
			wantMax:    0.4,
		},
		{
			name:       "exact semantic tag match",
			fieldName:  "denominator",
			semanticTag: "denominator",
			tagValue:   "",
			wantMin:    0.9,
			wantMax:    1.0,
		},
		{
			name:       "case insensitive match",
			fieldName:  "ACTUAL_BEDS",
			semanticTag: "beds",
			tagValue:   "actual_beds",
			wantMin:    0.9,
			wantMax:    1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateMatchScore(tt.fieldName, tt.semanticTag, tt.tagValue)
			if got < tt.wantMin || got > tt.wantMax {
				t.Errorf("CalculateMatchScore(%q, %q, %q) = %v, want between %v and %v",
					tt.fieldName, tt.semanticTag, tt.tagValue, got, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestAssignStatus(t *testing.T) {
	tests := []struct {
		name       string
		matchScore float64
		want       types.MappingStatus
	}{
		{"score 1.0", 1.0, types.StatusAgreed},
		{"score 0.9", 0.9, types.StatusAgreed},
		{"score 0.8", 0.8, types.StatusAgreed},
		{"score 0.79", 0.79, types.StatusPending},
		{"score 0.7", 0.7, types.StatusPending},
		{"score 0.5", 0.5, types.StatusPending},
		{"score 0.49", 0.49, types.StatusRejected},
		{"score 0.3", 0.3, types.StatusRejected},
		{"score 0.0", 0.0, types.StatusRejected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AssignStatus(tt.matchScore)
			if got != tt.want {
				t.Errorf("AssignStatus(%v) = %v, want %v", tt.matchScore, got, tt.want)
			}
		})
	}
}

func TestDetectDiscrepancies(t *testing.T) {
	// Create a caliber AST for testing
	tokenizer := dsldsl.NewTokenizer("分母 actual_beds 分子 actual_patients 时间范围 30天")
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("failed to tokenize: %v", err)
	}
	caliberAST, err := dsldsl.ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("failed to parse AST: %v", err)
	}

	tests := []struct {
		name           string
		sqlFields      []*types.SQLField
		caliberAST     *dsldsl.CaliberAST
		wantMinCount   int
		wantHasAgreed  bool
		wantHasPending bool
		wantHasRejected bool
	}{
		{
			name: "exact match fields",
			sqlFields: []*types.SQLField{
				types.NewSQLField("actual_beds", "emr", "", "int", 0),
				types.NewSQLField("actual_patients", "emr", "", "int", 1),
			},
			caliberAST:     caliberAST,
			wantMinCount:   2, // At least 2 (one per SQL field)
			wantHasAgreed:  true,
			wantHasPending: false,
			wantHasRejected: false,
		},
		{
			name: "similar but not exact match",
			sqlFields: []*types.SQLField{
				types.NewSQLField("planned_beds", "emr", "", "int", 0),
				types.NewSQLField("actual_patients", "emr", "", "int", 1),
			},
			caliberAST:     caliberAST,
			wantMinCount:   2,
			wantHasPending: true,
		},
		{
			name: "no matching fields",
			sqlFields: []*types.SQLField{
				types.NewSQLField("patient_name", "emr", "", "string", 0),
				types.NewSQLField("doctor_name", "emr", "", "string", 1),
			},
			caliberAST:      caliberAST,
			wantMinCount:    2,
			wantHasRejected: true,
		},
		{
			name:           "empty SQL fields",
			sqlFields:      []*types.SQLField{},
			caliberAST:     caliberAST,
			wantMinCount:   0,
			wantHasAgreed:  false,
			wantHasPending: false,
			wantHasRejected: false,
		},
		{
			name:           "nil SQL fields",
			sqlFields:      nil,
			caliberAST:     caliberAST,
			wantMinCount:   0,
			wantHasAgreed:  false,
			wantHasPending: false,
			wantHasRejected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetectDiscrepancies(tt.sqlFields, tt.caliberAST)

			if len(got) < tt.wantMinCount {
				t.Errorf("DetectDiscrepancies() returned %d items, want at least %d", len(got), tt.wantMinCount)
			}

			hasAgreed := false
			hasPending := false
			hasRejected := false

			for _, entry := range got {
				switch entry.Status {
				case types.DiscrepancyAgreed:
					hasAgreed = true
				case types.DiscrepancyPending:
					hasPending = true
				case types.DiscrepancyRejected:
					hasRejected = true
				}
			}

			if tt.wantHasAgreed && !hasAgreed {
				t.Error("expected at least one Agreed entry")
			}
			if tt.wantHasPending && !hasPending {
				t.Error("expected at least one Pending entry")
			}
			if tt.wantHasRejected && !hasRejected {
				t.Error("expected at least one Rejected entry")
			}
		})
	}
}

func TestBuildComparisonReport(t *testing.T) {
	deptCode := "D001"
	diseaseCode := "C001"

	entries := []*types.DiscrepancyEntry{
		{
			SQLField:        types.NewSQLField("actual_beds", "emr", "", "int", 0),
			ExpectedCaliber: "actual_beds",
			ActualCaliber:   "actual_beds",
			Description:     "字段与口径一致",
			Status:          types.DiscrepancyAgreed,
		},
		{
			SQLField:        types.NewSQLField("planned_beds", "emr", "", "int", 1),
			ExpectedCaliber: "actual_beds",
			ActualCaliber:   "planned_beds",
			Description:     "字段与口径存在差异",
			Status:          types.DiscrepancyPending,
		},
	}

	report := BuildComparisonReport(deptCode, diseaseCode, entries)

	if report.DepartmentCode != deptCode {
		t.Errorf("DepartmentCode = %q, want %q", report.DepartmentCode, deptCode)
	}
	if report.DiseaseCode != diseaseCode {
		t.Errorf("DiseaseCode = %q, want %q", report.DiseaseCode, diseaseCode)
	}
	if len(report.Entries) != len(entries) {
		t.Errorf("Entries count = %d, want %d", len(report.Entries), len(entries))
	}
	if report.GeneratedBy != "review-caliber-discrepancy-signoff" {
		t.Errorf("GeneratedBy = %q, want %q", report.GeneratedBy, "review-caliber-discrepancy-signoff")
	}
	if report.Summary == "" {
		t.Error("Summary should not be empty")
	}

	// Verify stats calculation
	stats := types.NewDiscrepancyStats(entries)
	if stats.Total != 2 {
		t.Errorf("stats.Total = %d, want 2", stats.Total)
	}
	if stats.Agreed != 1 {
		t.Errorf("stats.Agreed = %d, want 1", stats.Agreed)
	}
	if stats.Pending != 1 {
		t.Errorf("stats.Pending = %d, want 1", stats.Pending)
	}
}

func TestMatchFieldToCaliber(t *testing.T) {
	// Create a caliber AST
	tokenizer := dsldsl.NewTokenizer("分母 actual_beds 分子 numerator_count")
	tokens, err := tokenizer.Tokens()
	if err != nil {
		t.Fatalf("failed to tokenize: %v", err)
	}
	caliberAST, err := dsldsl.ParseCaliberAST(tokens)
	if err != nil {
		t.Fatalf("failed to parse AST: %v", err)
	}

	tests := []struct {
		name      string
		sqlField  *types.SQLField
		caliberAST *dsldsl.CaliberAST
		wantScoreMin float64
		wantStatus  types.MappingStatus
		wantErr    bool
	}{
		{
			name:     "exact match",
			sqlField: types.NewSQLField("actual_beds", "emr", "", "int", 0),
			caliberAST: caliberAST,
			wantScoreMin: 0.9,
			wantStatus:  types.StatusAgreed,
			wantErr:    false,
		},
		{
			name:     "nil sql field",
			sqlField: nil,
			caliberAST: caliberAST,
			wantScoreMin: 0.0,
			wantStatus:  types.StatusRejected,
			wantErr:    true,
		},
		{
			name:      "nil caliber AST",
			sqlField:  types.NewSQLField("actual_beds", "emr", "", "int", 0),
			caliberAST: nil,
			wantScoreMin: 0.0,
			wantStatus:  types.StatusRejected,
			wantErr:    false,
		},
		{
			name:     "similar field name",
			sqlField: types.NewSQLField("planned_beds", "emr", "", "int", 0),
			caliberAST: caliberAST,
			wantScoreMin: 0.1, // Low similarity between "planned_beds" and "actual_beds"
			wantStatus:  types.StatusRejected,
			wantErr:    false,
		},
		{
			name:     "no match",
			sqlField: types.NewSQLField("patient_name", "emr", "", "string", 0),
			caliberAST: caliberAST,
			wantScoreMin: 0.0,
			wantStatus:  types.StatusRejected,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapping, err := MatchFieldToCaliber(tt.sqlField, tt.caliberAST)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if mapping.MatchScore < tt.wantScoreMin {
				t.Errorf("MatchScore = %v, want >= %v", mapping.MatchScore, tt.wantScoreMin)
			}
			if mapping.Status != tt.wantStatus {
				t.Errorf("Status = %v, want %v", mapping.Status, tt.wantStatus)
			}
		})
	}
}

func TestSortDiscrepancies(t *testing.T) {
	entries := []*types.DiscrepancyEntry{
		{Status: types.DiscrepancyAgreed, SQLField: types.NewSQLField("z_field", "", "", "", 0)},
		{Status: types.DiscrepancyRejected, SQLField: types.NewSQLField("a_field", "", "", "", 0)},
		{Status: types.DiscrepancyPending, SQLField: types.NewSQLField("m_field", "", "", "", 0)},
		{Status: types.DiscrepancyRejected, SQLField: types.NewSQLField("b_field", "", "", "", 0)},
		{Status: types.DiscrepancyAgreed, SQLField: types.NewSQLField("y_field", "", "", "", 0)},
	}

	SortDiscrepancies(entries)

	// First should be Rejected (priority 0)
	if entries[0].Status != types.DiscrepancyRejected {
		t.Errorf("first entry status = %v, want Rejected", entries[0].Status)
	}
	// Last should be Agreed (priority 2)
	if entries[len(entries)-1].Status != types.DiscrepancyAgreed {
		t.Errorf("last entry status = %v, want Agreed", entries[len(entries)-1].Status)
	}
}

func TestDiscrepancyStats(t *testing.T) {
	entries := []*types.DiscrepancyEntry{
		{Status: types.DiscrepancyAgreed},
		{Status: types.DiscrepancyAgreed},
		{Status: types.DiscrepancyPending},
		{Status: types.DiscrepancyRejected},
		{Status: types.DiscrepancyRejected},
		{Status: types.DiscrepancyRejected},
	}

	stats := types.NewDiscrepancyStats(entries)

	if stats.Total != 6 {
		t.Errorf("Total = %d, want 6", stats.Total)
	}
	if stats.Agreed != 2 {
		t.Errorf("Agreed = %d, want 2", stats.Agreed)
	}
	if stats.Pending != 1 {
		t.Errorf("Pending = %d, want 1", stats.Pending)
	}
	if stats.Rejected != 3 {
		t.Errorf("Rejected = %d, want 3", stats.Rejected)
	}
	if stats.AgreedRate != 33.33333333333333 {
		t.Errorf("AgreedRate = %v, want ~33.33", stats.AgreedRate)
	}
}

func TestDiscrepancyStatsEmpty(t *testing.T) {
	stats := types.NewDiscrepancyStats([]*types.DiscrepancyEntry{})

	if stats.Total != 0 {
		t.Errorf("Total = %d, want 0", stats.Total)
	}
	if stats.AgreedRate != 0 {
		t.Errorf("AgreedRate = %v, want 0", stats.AgreedRate)
	}
}
