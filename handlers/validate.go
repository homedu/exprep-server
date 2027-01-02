package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"

	. "github.com/homedu/exprep/exprep-server/utils"
)

var root_users string

func init() {
	dir_users, err := FindRelDirFromExe("users")
	if err != nil {
		log.Printf("cannot locate USERS-ROOT directory: [%s], using default: ./users", err)
		root_users = "./users"
		return
	}
	root_users = dir_users
}

func validateUser(data []byte, reqUser bool) (M, string, string, error) {
	if IsReadableScalar(data) {
		data = ToJSON(M{
			"user": string(data),
		})
	}

	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil || parsed == nil || parsed == false {
		return nil, "", "", fmt.Errorf("invalid body data as JSON")
	}

	// 非对象(如数组/数字)时,jq 取字段会失败 -> 两个值都为空
	obj, _ := parsed.(map[string]any)
	user := GetField(obj, "user") // TODO: 实际应从 token 中提取

	if !SafeSegment(user) {
		return nil, user, "", fmt.Errorf("invalid user name [%s]", user)
	}

	dir_user := filepath.Join(root_users, user)
	if reqUser {
		if err := RequireDir(dir_user); err != nil {
			return nil, user, "", fmt.Errorf("USER [%s] NOT FOUND", user)
		}
	} else {
		if err := EnsureDir(dir_user); err != nil {
			return nil, user, "", fmt.Errorf("USER [%s] NOT PREPARED", user)
		}
	}

	return obj, user, dir_user, nil
}

// return parsed_obj, user, quiz, mPath, error
//
// mPath [key]: dir_user;
//
// mPath [key]: path_quiz; dir_quiz_ref; path_question_note; path_question_prompt; dir_group_ref;
//
// mPath [key]: dir_ans_rec; path_rec_correct; path_rec_incorrect; path_rec_blank;
//
// mPath [key]: path_rating;
func validateUserQuiz(data []byte, reqUser, reqQuiz, reqQid bool) (M, string, string, M, error) {
	if reqQuiz && !reqUser {
		return nil, "", "", nil, fmt.Errorf("Error Params: Required-Quiz MUST with Required-User")
	}
	if reqQid && (!reqUser || !reqQuiz) {
		return nil, "", "", nil, fmt.Errorf("Error Params: Required-Qid MUST BOTH with Required-User AND Required-Quiz")
	}

	mPath := M{}

	obj, user, dir_user, err := validateUser(data, reqUser)
	if err != nil {
		return nil, user, "", mPath, err
	}

	mPath["dir_user"] = dir_user

	quiz := GetField(obj, "quiz")
	if !SafeSegment(quiz) {
		return nil, user, quiz, mPath, fmt.Errorf("invalid quiz name [%s]", quiz)
	}

	path_quiz := filepath.Join(dir_user, "quiz_bank", quiz+".tsv")
	dir_quiz_ref := filepath.Join(dir_user, "quiz_bank", quiz)
	dir_ans_rec := filepath.Join(dir_user, "answer_record", quiz)
	path_rating := filepath.Join(dir_user, "rating", quiz+".tsv")

	mPath["path_quiz"] = path_quiz
	mPath["dir_quiz_ref"] = dir_quiz_ref
	mPath["dir_ans_rec"] = dir_ans_rec
	mPath["path_rating"] = path_rating

	qid := GetField(obj, "qid")
	if reqQid {
		if !IsUUID(qid) {
			return nil, user, quiz, mPath, fmt.Errorf("INVALID QID [%s]", qid)
		}
	}

	if reqQuiz {
		if err := RequireFile(path_quiz); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] File NOT FOUND (%v)", user, quiz, err)
		}
	} else {
		if err := EnsureFile(path_quiz); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] File NOT PREPARED (%v)", user, quiz, err)
		}
	}

	if err := EnsureDir(dir_quiz_ref); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] REFERENCE Dir NOT PREPARED (%v)", user, quiz, err)
	}
	if err := EnsureDir(dir_ans_rec); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] ANSWER RECORD Dir NOT PREPARED (%v)", user, quiz, err)
	}
	if err := EnsureFile(path_rating); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] RATING File NOT PREPARED (%v)", user, quiz, err)
	}

	///////////////////////////////////////////////////////

	dir_group_ref := filepath.Join(dir_quiz_ref, "group_ref")
	path_rec_correct := filepath.Join(dir_ans_rec, "correct.tsv")
	path_rec_incorrect := filepath.Join(dir_ans_rec, "incorrect.tsv")
	path_rec_blank := filepath.Join(dir_ans_rec, "blank.tsv")

	mPath["dir_group_ref"] = dir_group_ref
	mPath["path_rec_correct"] = path_rec_correct
	mPath["path_rec_incorrect"] = path_rec_incorrect
	mPath["path_rec_blank"] = path_rec_blank

	if err := EnsureDir(dir_group_ref); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] Group Reference Dir NOT PREPARED (%v)", user, quiz, err)
	}
	if err := EnsureFile(path_rec_correct); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] Answer Record (Correct) File NOT PREPARED (%v)", user, quiz, err)
	}
	if err := EnsureFile(path_rec_incorrect); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] Answer Record (Incorrect) File NOT PREPARED (%v)", user, quiz, err)
	}
	if err := EnsureFile(path_rec_blank); err != nil {
		return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] Answer Record (Blank) File NOT PREPARED (%v)", user, quiz, err)
	}

	if qid != "" && SafeSegment(qid) {
		path_question_note := filepath.Join(dir_quiz_ref, "question_note", qid+".html")
		path_question_prompt := filepath.Join(dir_quiz_ref, "question_prompt", qid+".html")

		mPath["path_question_note"] = path_question_note
		mPath["path_question_prompt"] = path_question_prompt

		if err := EnsureFile(path_question_note); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] Question Note File NOT PREPARED (%v)", user, quiz, err)
		}
		if err := EnsureFile(path_question_prompt); err != nil {
			return nil, user, quiz, mPath, fmt.Errorf("USER [%s] QUIZ [%s] Question Prompt File NOT PREPARED (%v)", user, quiz, err)
		}
	}

	return obj, user, quiz, mPath, nil
}
