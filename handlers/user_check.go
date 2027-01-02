package handlers

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	. "github.com/homedu/exprep/exprep-server/utils"
	"github.com/nats-io/nats.go"
)

func trimAnySuffix(s string, suffixes ...string) string {
	for _, suffix := range suffixes {
		s = strings.TrimSuffix(s, suffix)
	}
	return s
}

func UserCheck(ctx context.Context, msg *nats.Msg) ([]byte, error) {
	CHECK_USER := string(msg.Data)
	CHECK_USER = trimAnySuffix(CHECK_USER, "/editor", ".editor", "/EDITOR", ".EDITOR")

	DIR_USERS := "./users"
	users, err := ListSubDirs(DIR_USERS)
	if err != nil {
		return nil, err
	}
	if CHECK_USER == "*USER-LIST*" {
		data, err := json.Marshal(users)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
	return []byte(strconv.FormatBool(slices.Contains(users, CHECK_USER))), nil
}
