package handlers

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/homedu/exprep/exprep-server/utils"
	"github.com/nats-io/nats.go"
)

func GroupRefFetch(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	params, _, _, mPath, err := validateUserQuiz(msg.Data, true, true, false)
	if err != nil {
		return ToJSON(M{
			"status":  "fail",
			"content": "",
			"info":    "no content",
		}), err
	}

	group := GetField(params, "group")
	if len(group) == 0 {
		return ToJSON(M{
			"status":  "success",
			"content": "",
			"info":    "no content",
		}), nil
	}

	dir_group_ref := GetField(mPath, "dir_group_ref")
	group_ref_file := filepath.Join(dir_group_ref, group+".html")
	defer RemoveIfEmpty(group_ref_file)
	if err := EnsureFile(group_ref_file); err != nil {
		return nil, err
	}

	content, err := os.ReadFile(group_ref_file)
	if err != nil {
		return ToJSON(M{
			"status":  "fail",
			"content": "",
			"info":    "no content",
		}), err
	}

	return ToJSON(M{
		"status":  "success",
		"content": string(content),
		"info":    "",
	}), nil
}
