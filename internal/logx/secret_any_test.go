package logx

import (
	"errors"
	"log/slog"
	"strings"
	"testing"
)

type tcStringer string

func (t tcStringer) String() string { return string(t) }

func TestMaskAttrMasksKindAnyErrorAndStringer(t *testing.T) {
	tc := makeTC("100000001")
	errAttr := maskAttr(slog.Any("err", errors.New("bad id "+tc)))
	if strings.Contains(errAttr.Value.String(), tc) || !strings.Contains(errAttr.Value.String(), "***") {
		t.Fatalf("KindAny error leaked TC: %q", errAttr.Value.String())
	}
	strAttr := maskAttr(slog.Any("info", tcStringer("user "+tc)))
	if strings.Contains(strAttr.Value.String(), tc) || !strings.Contains(strAttr.Value.String(), "***") {
		t.Fatalf("KindAny stringer leaked TC: %q", strAttr.Value.String())
	}
}
