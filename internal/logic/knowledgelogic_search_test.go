package logic

import (
	"math"
	"reflect"
	"testing"

	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func TestStatusCountsTable(t *testing.T) {
	empty := map[string]int64{
		"uploaded": 0, "processing": 0, "indexed": 0, "failed": 0, "queued": 0, "completed": 0,
	}
	tests := []struct {
		name string
		rows []contract.KnowledgeStatusCount
		want map[string]int64
	}{
		{"nil rows", nil, empty},
		{"empty rows", []contract.KnowledgeStatusCount{}, empty},
		{"known statuses", []contract.KnowledgeStatusCount{
			{Status: "indexed", Count: 12},
			{Status: "failed", Count: 2},
		}, map[string]int64{
			"uploaded": 0, "processing": 0, "indexed": 12, "failed": 2, "queued": 0, "completed": 0,
		}},
		{"last duplicate wins", []contract.KnowledgeStatusCount{
			{Status: "queued", Count: 3},
			{Status: "queued", Count: 7},
		}, map[string]int64{
			"uploaded": 0, "processing": 0, "indexed": 0, "failed": 0, "queued": 7, "completed": 0,
		}},
		{"unknown status is included", []contract.KnowledgeStatusCount{
			{Status: "archived", Count: -1},
		}, map[string]int64{
			"uploaded": 0, "processing": 0, "indexed": 0, "failed": 0, "queued": 0, "completed": 0, "archived": -1,
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := statusCounts(tc.rows)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("statusCounts() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestReciprocalRankScoreTable(t *testing.T) {
	tests := []struct {
		name                    string
		vectorRank, lexicalRank int
		want                    float64
	}{
		{"no ranks", 0, 0, 0},
		{"negative ranks are ignored", -1, -5, 0},
		{"vector only rank one", 1, 0, 0.5},
		{"lexical only rank one", 0, 1, 0.5},
		{"both rank one", 1, 1, 1},
		{"both rank two", 2, 2, 61.0 / 62.0},
		{"vector rank 61 only", 61, 0, 61.0 / 242.0},
		{"asymmetric ranks", 100, 1, 0.5 + 61.0/320.0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := reciprocalRankScore(tc.vectorRank, tc.lexicalRank)
			if math.Abs(got-tc.want) > 1e-12 {
				t.Fatalf("reciprocalRankScore(%d, %d) = %.15g, want %.15g", tc.vectorRank, tc.lexicalRank, got, tc.want)
			}
		})
	}
	if !(reciprocalRankScore(1, 1) > reciprocalRankScore(2, 1) && reciprocalRankScore(2, 1) > reciprocalRankScore(3, 1)) {
		t.Fatal("score must decrease as a rank gets worse")
	}
}
