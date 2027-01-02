package utils

import (
	"crypto/rand"
	"fmt"
	"testing"
)

func TestColumnList(t *testing.T) {
	col, _ := ColumnList("../users/qmiao/quiz_bank/AZ-900.tsv", 26)
	t.Log(col)
}

func TestExistsInTSV(t *testing.T) {
	b := ExistsInTSV("../users/qmiao/quiz_bank/AZ-900.tsv", 1, "15b4319d-fcdd-4605-ac4e-5938506d090e")
	t.Log(b)
}

func TestDeleteRowsByValueTSV(t *testing.T) {
	n, err := DeleteRowsByValuesTSV("../users/qmiao/quiz_bank/AZ-900.tsv", 2, "MS")
	t.Log(n, err)
}

func TestWriteTSV(t *testing.T) {
	UpsertTSV("./test.tsv", 1, "ABCDE", 244, NowS(), true)
}

func TestLoadMapFromTSV(t *testing.T) {
	r, err := LoadMapFromTSV[string]("./test.tsv", 1, 5)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(r)
}

func TestScanTSV(t *testing.T) {
	ScanTSV("./test.tsv", func(row int, m map[int]any) bool {
		fmt.Println(row, m[5])
		if row == 1 {
			m[1] = rand.Text()
		}
		return m[2] != "ZZZ"
	})
}

func TestIsServiceRunning(t *testing.T) {
	r, err := IsServiceRunning("caddy")
	if err == nil {
		fmt.Println(r)
	}
}

func TestFindPIDsByName(t *testing.T) {
	if ids, err := FindPIDsByName("nats-server"); err == nil {
		fmt.Println(ids)
	}
}

func TestFileContainsLine(t *testing.T) {
	ok, err := FileContainsLine("/etc/caddy/Caddyfile", "root * /var/www/exprep_users")
	if err != nil {
		fmt.Println(ok, err)
	}
	fmt.Println(ok)
}

func TestPortListen(t *testing.T) {
	fmt.Println(CheckLocalLinuxPorts(4222, 9222))
	fmt.Println(CheckPorts("localhost", []int{4222, 9222}))
}

func TestGetLocalIP(t *testing.T) {
	fmt.Println(GetLocalIP())
}
