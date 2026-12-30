package local

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsCredentialsPrivate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "secrets")
	if err := Setup(dir); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir, filepath.Join(dir, "control_token"), filepath.Join(dir, "database_password")} {
		sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
		if err != nil {
			t.Fatal(err)
		}
		acl := sd.String()
		if !strings.HasPrefix(acl, "D:P") || strings.Count(acl, "(A;") != 3 ||
			strings.Contains(acl, ";;;BU)") || strings.Contains(acl, ";;;AU)") || strings.Contains(acl, ";;;WD)") {
			t.Errorf("expected a protected ACL restricted to the owner, SYSTEM and administrators on %s", filepath.Base(path))
		}
	}
}
