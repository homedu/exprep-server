package handlers

import (
	"context"
	"encoding/json"
	"path/filepath"

	. "github.com/homedu/exprep/exprep-server/utils"
	"github.com/nats-io/nats.go"
)

func QuizList(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, dir_user, err := validateUser(msg.Data, true)
	if err != nil {
		return ToJSON([]string{}), err
	}
	dir_quiz_bank := filepath.Join(dir_user, "quiz_bank")
	if err := EnsureDir(dir_quiz_bank); err != nil {
		return ToJSON([]string{}), err
	}
	quizzes, err := ListDeepFiles(dir_quiz_bank, true, ".tsv")
	if err != nil {
		return ToJSON([]string{}), err
	}
	data, err := json.Marshal(quizzes)
	if err != nil {
		return ToJSON([]string{}), err
	}
	return data, nil
}
