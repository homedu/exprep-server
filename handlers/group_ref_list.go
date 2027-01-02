package handlers

import (
	"context"

	. "github.com/homedu/exprep/exprep-server/utils"
	"github.com/nats-io/nats.go"
)

func GroupRefList(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	_, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		return ToJSON([]string{}), err
	}

	dir_group_ref := GetField(mPath, "dir_group_ref")
	list, err := ListDeepFileNames(dir_group_ref, true, ".html")
	if err != nil || len(list) == 0 {
		return ToJSON([]string{}), err
	}
	return ToJSON(list), nil
}
