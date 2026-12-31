package optimizer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMinifyScript(t *testing.T) {
	in := "/* remove me */ window.answer = 42;"
	got := MinifyScript(in)
	if !bytes.Equal(got, []byte("window.answer=42")) {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestPatchSantd(t *testing.T) {
	out := filepath.Join(t.TempDir(), "santd.min.js")
	PatchSantd("../src/lib/santd@1.1.3/santd.js", out)
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, plugin := range []string{"utc", "localeData", "customParseFormat", "weekOfYear", "weekYear", "advancedFormat"} {
		if !bytes.Contains(got, []byte("dayjs_plugin_"+plugin)) {
			t.Errorf("missing Day.js plugin %s", plugin)
		}
	}
}
