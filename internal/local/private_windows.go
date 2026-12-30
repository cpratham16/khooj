package local

import (
	"os"

	"golang.org/x/sys/windows"
)

// Windows chmod only controls the read-only flag. Replace inherited grants
// before writing any secrets, including on checkouts shared with other users.
func restrict(path string, mode os.FileMode) error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	flags := ""
	if mode.IsDir() {
		flags = "OICI"
	}
	allow := func(sid string) string { return "(A;" + flags + ";FA;;;" + sid + ")" }
	sd, err := windows.SecurityDescriptorFromString("D:P" + allow(user.User.Sid.String()) + allow("SY") + allow("BA"))
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}
