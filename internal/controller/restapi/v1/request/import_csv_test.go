package request

import (
	"strings"
	"testing"
)

func TestReadImportCSV(t *testing.T) {
	rows, err := ReadImportCSV(strings.NewReader("\ufeff代码,名称\r\n001,\"测试,样本\"\r\n"))
	if err != nil || len(rows) != 1 || rows[0]["代码"] != "001" || rows[0]["名称"] != "测试,样本" {
		t.Fatalf("%+v %v", rows, err)
	}
	for _, s := range []string{"", "A,A\nx,y", "A,B\nx", "A\n\xff", "A\n" + strings.Repeat("x\n", 20001)} {
		if _, err := ReadImportCSV(strings.NewReader(s)); err == nil {
			t.Fatal("invalid CSV accepted")
		}
	}
}
