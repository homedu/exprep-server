package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/homedu/exprep/exprep-server/handlers"
	. "github.com/homedu/exprep/exprep-server/utils"
	natsmgr "github.com/homedu/nats-service-manager"
	"github.com/nats-io/nats.go"
)

//go:embed nats-sub.json
var CFG_NATS_SUB []byte

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func init() {

	if wd, err := GetWorkDir(); err == nil {
		if ed, err := GetExecutableDir(); err == nil {
			if wd == ed {
				goto NEXT
			}
		}
	}
	log.Fatalf("WorkDir must be same as ExecutableDir")

NEXT:

	const CADDY_SERVICE = "caddy"
	if ok, err := IsServiceRunning(CADDY_SERVICE); err != nil || !ok {
		log.Fatalf("[%s] service is NOT running", CADDY_SERVICE)
	}

	const CADDY_CONFIG = "/etc/caddy/Caddyfile"
	const CADDY_HOST_ROOT = "/var/www/exprep_users"
	if ok, err := FileContainsLine(CADDY_CONFIG, "root * "+CADDY_HOST_ROOT); err != nil || !ok {
		log.Fatalf("caddy host root [%s] is NOT configured in [%s]", CADDY_HOST_ROOT, CADDY_CONFIG)
	}

	const NS_PROCESS = "nats-server"
	if ids, err := FindPIDsByName(NS_PROCESS); err != nil || len(ids) == 0 {
		log.Fatalf("[%s] process is NOT running", NS_PROCESS)
	}

	// 4222, 9222, same as configured in nats-server.conf
	NS_PORTS := []int{4222, 9222}
	if ok, err := CheckLocalLinuxPorts(NS_PORTS...); err != nil || !ok {
		log.Fatalf("%s ports [%d] [%d] are NOT all listening well", NS_PROCESS, NS_PORTS[0], NS_PORTS[1])
	}

	// same as above go:embed
	// if err := CopyFile("./nats-sub.json", filepath.Join(CADDY_HOST_ROOT, "/sys/nats-sub.json")); err != nil {
	// 	log.Fatalf("Copy nats-sub.json to Caddy HOST [%s] error: %v", CADDY_HOST_ROOT, err)
	// }
}

func main() {

	IP := GetLocalIP()

	nc, err := nats.Connect(fmt.Sprintf("%s:4222", IP),
		nats.Name("exprep-service"),
		nats.MaxReconnects(-1),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	mgr := natsmgr.NewManager(nc)

	//////////////////////////////////////////////////////////////

	n := 10
	must(mgr.Register("user-check", n, handlers.UserCheck))
	must(mgr.Register("skill-list", n, handlers.SkillList))
	must(mgr.Register("quiz-new", n, handlers.QuizNew))
	must(mgr.Register("quiz-make", n, handlers.QuizMake))
	must(mgr.Register("quiz-list", n, handlers.QuizList))
	must(mgr.Register("quiz-fetch", n, handlers.QuizFetch))
	must(mgr.Register("quiz-delete", n, handlers.QuizDelete))
	must(mgr.Register("quiz-by-qid", n, handlers.QuizByQuestionID))
	must(mgr.Register("questions-rate-fetch", n, handlers.QuestionsRateFetch))
	must(mgr.Register("question-rate", n, handlers.RateQuestion))
	must(mgr.Register("question-rate-fetch", n, handlers.QuestionRateFetch))
	must(mgr.Register("question-prompt-save", n, handlers.QuestionPromptSave))
	must(mgr.Register("question-prompt-fetch", n, handlers.QuestionPromptFetch))
	must(mgr.Register("question-note-save", n, handlers.QuestionNoteSave))
	must(mgr.Register("question-note-fetch", n, handlers.QuestionNoteFetch))
	must(mgr.Register("question-fetch", n, handlers.QuestionFetch))
	must(mgr.Register("question-delete", n, handlers.QuestionDelete))
	must(mgr.Register("qid-prevnext", n, handlers.QidPrevNext))
	must(mgr.Register("qa-count", n, handlers.QACount))
	must(mgr.Register("group-list", n, handlers.GroupList))
	must(mgr.Register("group-ref-list", n, handlers.GroupRefList))
	must(mgr.Register("group-ref-delete", n, handlers.GroupRefDelete))
	must(mgr.Register("group-ref-save", n, handlers.GroupRefSave))
	must(mgr.Register("group-ref-fetch", n, handlers.GroupRefFetch))
	must(mgr.Register("groups-ref-fetch", n, handlers.GroupsRefFetch))
	must(mgr.Register("answer-record", n, handlers.AnswerRecord))

	//////////////////////////////////////////////////////////////

	var mCfgNatsSub M
	if err := json.Unmarshal(CFG_NATS_SUB, &mCfgNatsSub); err != nil {
		fmt.Println("解析文件失败:", err)
		return
	}

	SUBJECTS, err := AnysToStrs(slices.Collect(maps.Values(mCfgNatsSub)))
	if !EqualIgnoreOrder(SUBJECTS, mgr.Subjects()) {
		d1 := Difference(SUBJECTS, mgr.Subjects())
		b1, _ := json.MarshalIndent(d1, "", "  ")
		fmt.Printf("没有注册的SUBJECT: %v\n", string(b1))

		d2 := Difference(mgr.Subjects(), SUBJECTS)
		b2, _ := json.MarshalIndent(d2, "", "  ")
		fmt.Printf("无效(不会被使用的)SUBJECTS: %v\n", string(b2))
	}

	// fmt.Println("All Subjects:", mgr.Subjects())
	// log.Println("Registered Subjects:", mgr.Subjects())

	//////////////////////////////////////////////////////////////

	subInfoSvr := startSubInfoServer(":8081", mCfgNatsSub)
	log.Printf("GET  http://%s:8081/cfg/subjects\n", IP)

	uploadSvr := startUploadServer(":8082")
	log.Printf("POST http://%s:8082/api/upload/image\n", IP)
	log.Printf("POST http://%s:8082/api/upload/video\n", IP)
	log.Printf("GET  http://%s:8082/download/{file}\n", IP)

	//////////////////////////////////////////////////////////////

	if err := mgr.Start(); err != nil {
		log.Fatal(err)
	}
	log.Println("services working...")

	// 等待退出信号
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-sigCtx.Done()

	// 优雅关闭：最多等 15 秒
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 先停止接收新的 HTTP 请求并等待在途请求完成，再关闭 mgr
	if err := subInfoSvr.Shutdown(ctx); err != nil {
		log.Printf("subject info server shutdown: %v", err)
	}
	if err := uploadSvr.Shutdown(ctx); err != nil {
		log.Printf("upload server shutdown: %v", err)
	}
	if err := mgr.Close(ctx); err != nil {
		log.Printf("nats-mgr shutdown: %v", err)
	}
	log.Printf("stats: %+v", mgr.Stats())
}
