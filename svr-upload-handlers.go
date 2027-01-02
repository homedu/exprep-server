package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	. "github.com/homedu/exprep/exprep-server/utils"
)

// defaultMaxUploadBytes 在 maxUploadBytes <= 0 时生效
const defaultMaxUploadBytes int64 = 512 << 20

type fileType struct {
	contentType string
	inline      bool // 是否允许浏览器直接打开
}

// 允许上传的扩展名，按业务需要增删。不要加入 html、svg、xml、js 等可执行脚本的类型。
var allowedTypes = map[string]fileType{
	".jpg":  {"image/jpeg", true},
	".jpeg": {"image/jpeg", true},
	".png":  {"image/png", true},
	".gif":  {"image/gif", true},
	".webp": {"image/webp", true},
	".bmp":  {"image/bmp", true},
	".mp4":  {"video/mp4", true},
	".webm": {"video/webm", true},
	".mov":  {"video/quicktime", true},
	".mp3":  {"audio/mpeg", true},
	".m4a":  {"audio/mp4", true},
	".wav":  {"audio/wav", true},
	".ogg":  {"audio/ogg", true},
	".pdf":  {"application/pdf", true},
	".txt":  {"text/plain; charset=utf-8", false},
	".csv":  {"text/csv; charset=utf-8", false},
	".doc":  {"application/msword", false},
	".docx": {"application/vnd.openxmlformats-officedocument.wordprocessingml.document", false},
	".xls":  {"application/vnd.ms-excel", false},
	".xlsx": {"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", false},
	".ppt":  {"application/vnd.ms-powerpoint", false},
	".pptx": {"application/vnd.openxmlformats-officedocument.presentationml.presentation", false},
	".zip":  {"application/zip", false},
}

var guidRegex = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

func joinPublicURL(base, relSlash string) string {
	parts := strings.Split(strings.TrimLeft(relSlash, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return fmt.Sprintf("%s/%s", strings.TrimRight(base, "/"), strings.Join(parts, "/"))
}

// openRoot 打开上传根目录。之后经由 os.Root 的访问都无法逃逸出该目录。
func openRoot(dir string) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

func mkGetUploadsHandler(uploadDir string) (http.Handler, error) {
	root, err := openRoot(uploadDir)
	if err != nil {
		return nil, err
	}
	const prefix = "/download/"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		// r.URL.Path 已经是解码后的路径
		name, ok := strings.CutPrefix(r.URL.Path, prefix)
		if !ok {
			http.NotFound(w, r)
			return
		}
		f, err := root.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()

		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}

		// 不在白名单内的历史文件一律按二进制附件下载
		t, ok := allowedTypes[strings.ToLower(path.Ext(info.Name()))]
		if !ok {
			t = fileType{contentType: "application/octet-stream"}
		}
		h := w.Header()
		h.Set("Content-Type", t.contentType)
		h.Set("X-Content-Type-Options", "nosniff")
		if !t.inline {
			h.Set("Content-Disposition", "attachment")
		}
		// 支持 Last-Modified 和 Range / 206
		http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	}), nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, M{"errno": 1, "message": message})
}

// serverError 把细节写进日志，不返回给客户端
func serverError(w http.ResponseWriter, err error) {
	log.Printf("upload: %v", err)
	writeError(w, http.StatusInternalServerError, "upload failed")
}

// createUnique 在 dir 下新建文件，绝不覆盖已有文件
func createUnique(root *os.Root, dir, ext string) (*os.File, string, error) {
	useTimestamp := guidRegex.MatchString(dir)
	stamp := strconv.FormatInt(time.Now().Unix(), 10)

	for i := range 1000 {
		name := stamp
		if !useTimestamp {
			name = uuid.NewV4().String()
		} else if i > 0 {
			name = fmt.Sprintf("%s_%d", stamp, i)
		}
		rel := path.Join(dir, name+ext)
		f, err := root.OpenFile(rel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return f, rel, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", errors.New("no free file name")
}

func mkPostUploadHandler(uploadDir, publicBaseURL string, maxUploadBytes int64) (http.Handler, error) {
	root, err := openRoot(uploadDir)
	if err != nil {
		return nil, err
	}
	if maxUploadBytes <= 0 {
		maxUploadBytes = defaultMaxUploadBytes
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				writeError(w, http.StatusRequestEntityTooLarge, "file too large")
				return
			}
			log.Printf("upload: parse form: %v", err)
			writeError(w, http.StatusBadRequest, "invalid multipart form")
			return
		}
		defer r.MultipartForm.RemoveAll()

		// 接受任意字段名；按字段名排序，保证结果确定
		files := r.MultipartForm.File
		keys := slices.Sorted(maps.Keys(files))
		if len(keys) == 0 || len(files[keys[0]]) == 0 {
			writeError(w, http.StatusBadRequest, "No file uploaded")
			return
		}
		header := files[keys[0]][0]

		ext := strings.ToLower(path.Ext(header.Filename))
		if _, ok := allowedTypes[ext]; !ok {
			writeError(w, http.StatusUnsupportedMediaType, "file type not allowed")
			return
		}

		dirParam := r.FormValue("dir")
		if strings.ContainsRune(dirParam, '\x00') {
			writeError(w, http.StatusBadRequest, "invalid dir")
			return
		}
		dir := strings.TrimPrefix(path.Clean("/"+strings.ReplaceAll(dirParam, `\`, "/")), "/")
		if len(dir) == 0 {
			dir = "."
		}

		src, err := header.Open()
		if err != nil {
			serverError(w, err)
			return
		}
		defer src.Close()

		if err := root.MkdirAll(dir, 0o755); err != nil {
			serverError(w, err)
			return
		}
		dst, rel, err := createUnique(root, dir, ext)
		if err != nil {
			serverError(w, err)
			return
		}
		_, copyErr := io.Copy(dst, src)
		if err := errors.Join(copyErr, dst.Close()); err != nil {
			_ = root.Remove(rel) // 清理不完整的文件
			serverError(w, err)
			return
		}

		WriteJSON(w, http.StatusOK, M{
			"errno": 0,
			"data": M{
				"url":  joinPublicURL(publicBaseURL, rel),
				"alt":  header.Filename,
				"href": "",
			},
		})
	}), nil
}
