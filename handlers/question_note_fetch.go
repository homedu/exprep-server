package handlers

import (
	"context"
	"fmt"
	"os"

	. "github.com/homedu/exprep/exprep-server/utils"
	"github.com/nats-io/nats.go"
)

func QuestionNoteFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, quiz, mPath, err := validateUserQuiz(msg.Data, true, true, true)
	if err != nil {
		return nil, err
	}

	qid := GetField(params, "qid")
	if !IsUUID(qid) {
		return nil, fmt.Errorf("qid is invalid")
	}

	question_note_file := GetField(mPath, "path_question_note")
	defer RemoveIfEmpty(question_note_file)
	if err := EnsureFile(question_note_file); err != nil {
		return nil, err
	}

	note, err := os.ReadFile(question_note_file)
	if err != nil {
		return nil, err
	}

	return ToJSON(M{
		"status": "success",
		"time":   NowS(),
		"note":   string(note),
		"info":   fmt.Sprintf("Quiz [%s] note file [%s] is fetched", quiz, qid),
	}), nil
}
