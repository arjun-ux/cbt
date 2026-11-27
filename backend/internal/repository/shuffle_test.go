package repository

import (
	"testing"

	"lms-backend/internal/models"
)

func TestShuffleOptionsDeterministically(t *testing.T) {
	opts := []models.QuestionOption{
		{Key: "A", Text: "Opsi 1", IsCorrect: false},
		{Key: "B", Text: "Opsi 2", IsCorrect: true},
		{Key: "C", Text: "Opsi 3", IsCorrect: false},
		{Key: "D", Text: "Opsi 4", IsCorrect: false},
	}

	attemptID := "attempt-uuid-12345"
	questionID := "question-uuid-67890"

	// 1. Deterministic test: Running twice with identical attemptID + questionID must produce identical order
	res1, correctKey1 := shuffleOptionsDeterministically(attemptID, questionID, opts)
	res2, correctKey2 := shuffleOptionsDeterministically(attemptID, questionID, opts)

	if len(res1) != len(opts) {
		t.Fatalf("expected %d options, got %d", len(opts), len(res1))
	}
	if correctKey1 != correctKey2 {
		t.Errorf("mismatch in deterministic correct key: %s vs %s", correctKey1, correctKey2)
	}
	for i := range res1 {
		if res1[i].Key != res2[i].Key || res1[i].Text != res2[i].Text {
			t.Errorf("mismatch at index %d: res1=%+v, res2=%+v", i, res1[i], res2[i])
		}
	}

	// 2. Options must retain mapped ABCD keys
	expectedKeys := []string{"A", "B", "C", "D"}
	for i, opt := range res1 {
		if opt.Key != expectedKeys[i] {
			t.Errorf("expected display key %s, got %s", expectedKeys[i], opt.Key)
		}
	}
}
